package memory

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

func samePath(a, b string) bool {
	a, b = filepath.Clean(a), filepath.Clean(b)
	if os.PathSeparator == '\\' {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func isFSRoot(p string) bool { return filepath.Dir(p) == p }

func hasMarker(dir string) bool {
	for _, m := range []string{".dbridge", ".git"} {
		if _, err := os.Stat(filepath.Join(dir, m)); err == nil {
			return true
		}
	}
	return false
}

// ResolveProject finds the project root for path: the nearest ancestor
// (inclusive) containing .dbridge or .git, else the path itself. The user's
// home directory and filesystem roots are refused.
func ResolveProject(path string) (Project, error) {
	if strings.TrimSpace(path) == "" {
		wd, err := os.Getwd()
		if err != nil {
			return Project{}, err
		}
		path = wd
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return Project{}, err
	}
	abs = filepath.Clean(abs)
	fi, err := os.Stat(abs)
	if err != nil {
		return Project{}, fmt.Errorf("memory: project path %q is not accessible: %w", abs, err)
	}
	if !fi.IsDir() {
		abs = filepath.Dir(abs)
	}
	home, _ := os.UserHomeDir()
	isForbidden := func(p string) bool {
		return isFSRoot(p) || (home != "" && samePath(p, home))
	}
	if isForbidden(abs) {
		return Project{}, fmt.Errorf("memory: refusing %q as a project root (home or filesystem root); pass a project_path inside a project", abs)
	}
	root := abs
	for dir := abs; !isForbidden(dir); dir = filepath.Dir(dir) {
		if hasMarker(dir) {
			root = dir
			break
		}
	}
	name := strings.ToLower(strings.TrimSpace(filepath.Base(root)))
	if name == "" || name == "." || name == string(os.PathSeparator) {
		name = "project"
	}
	return Project{Root: root, Name: name, DBPath: filepath.Join(root, ".dbridge", "memory.db")}, nil
}

type registryFile struct {
	Projects []ProjectInfo `json:"projects"`
}

// Manager caches one Store per project root and keeps a registry of them.
type Manager struct {
	mu           sync.Mutex
	registryPath string
	stores       map[string]*Store
	layers       map[string]*Store // global and project-layer stores, not in the repo registry
}

// NewManager creates a manager; "" uses ~/.oramcp/memory-projects.json.
func NewManager(registryPath string) *Manager {
	if registryPath == "" {
		if home, err := os.UserHomeDir(); err == nil {
			registryPath = filepath.Join(home, ".oramcp", "memory-projects.json")
		}
	}
	return &Manager{registryPath: registryPath, stores: map[string]*Store{}, layers: map[string]*Store{}}
}

// Open resolves path to a project and returns its (cached) store. Registry
// write failures do not prevent opening the project.
func (m *Manager) Open(path string) (*Store, Project, error) {
	p, err := ResolveProject(path)
	if err != nil {
		return nil, Project{}, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	st := m.stores[p.Root]
	if st == nil {
		if st, err = Open(p.DBPath); err != nil {
			return nil, Project{}, err
		}
		m.stores[p.Root] = st
	}
	_ = m.updateRegistry(func(r *registryFile) {
		for i := range r.Projects {
			if samePath(r.Projects[i].Root, p.Root) {
				r.Projects[i].LastOpenedAt, r.Projects[i].Name, r.Projects[i].DBPath = time.Now().UTC(), p.Name, p.DBPath
				return
			}
		}
		r.Projects = append(r.Projects, ProjectInfo{Root: p.Root, Name: p.Name, DBPath: p.DBPath, LastOpenedAt: time.Now().UTC()})
	})
	return st, p, nil
}

// Projects lists known projects, most recently opened first.
func (m *Manager) Projects() ([]ProjectInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, err := m.readRegistry()
	if err != nil {
		return nil, err
	}
	out := r.Projects
	if out == nil {
		out = []ProjectInfo{}
	}
	for i := range out {
		_, err := os.Stat(out[i].DBPath)
		out[i].Exists = err == nil
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].LastOpenedAt.After(out[j].LastOpenedAt) })
	return out, nil
}

// Forget removes a project from the registry; the database is never deleted.
func (m *Manager) Forget(root string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	root = filepath.Clean(root)
	for k, st := range m.stores {
		if samePath(k, root) {
			st.Close()
			delete(m.stores, k)
		}
	}
	return m.updateRegistry(func(r *registryFile) {
		kept := r.Projects[:0]
		for _, p := range r.Projects {
			if !samePath(p.Root, root) {
				kept = append(kept, p)
			}
		}
		r.Projects = kept
	})
}

// CloseAll closes every cached store.
func (m *Manager) CloseAll() {
	m.mu.Lock()
	defer m.mu.Unlock()
	for k, st := range m.stores {
		st.Close()
		delete(m.stores, k)
	}
	for k, st := range m.layers {
		st.Close()
		delete(m.layers, k)
	}
}

func (m *Manager) readRegistry() (registryFile, error) {
	var r registryFile
	if m.registryPath == "" {
		return r, errors.New("memory: registry path unavailable")
	}
	data, err := os.ReadFile(m.registryPath)
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	if err := json.Unmarshal(data, &r); err != nil {
		return r, fmt.Errorf("memory: corrupt registry %s: %w", m.registryPath, err)
	}
	return r, nil
}

// updateRegistry reads, mutates and atomically rewrites the registry (0600).
func (m *Manager) updateRegistry(mutate func(*registryFile)) error {
	r, err := m.readRegistry()
	if err != nil {
		return err
	}
	mutate(&r)
	if r.Projects == nil {
		r.Projects = []ProjectInfo{}
	}
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	dir := filepath.Dir(m.registryPath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".memory-projects-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o600); err != nil && os.PathSeparator != '\\' {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), m.registryPath)
}

var layerIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// layerStore opens (and caches) a store under <data dir>/memory/<rel>.
func (m *Manager) layerStore(key string, rel ...string) (*Store, error) {
	if m.registryPath == "" {
		return nil, errors.New("memory: data directory unavailable")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if st := m.layers[key]; st != nil {
		return st, nil
	}
	parts := append([]string{filepath.Dir(m.registryPath), "memory"}, rel...)
	st, err := Open(filepath.Join(parts...))
	if err != nil {
		return nil, err
	}
	m.layers[key] = st
	return st, nil
}

// OpenGlobal returns the global memory store (<data dir>/memory/global.db),
// shared by every project and repository.
func (m *Manager) OpenGlobal() (*Store, error) {
	return m.layerStore("global", "global.db")
}

// OpenProjectLayer returns the memory store of a project (workspace) shared by
// its repositories. The id must be [A-Za-z0-9_-]+.
func (m *Manager) OpenProjectLayer(projectID string) (*Store, error) {
	if !layerIDPattern.MatchString(projectID) {
		return nil, fmt.Errorf("memory: invalid project id %q", projectID)
	}
	return m.layerStore("project:"+projectID, "projects", projectID+".db")
}
