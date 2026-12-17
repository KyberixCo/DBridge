package repocheck

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
)

// createLocalFile publishes a completed file without replacing an existing
// entry, including a symlink. The temporary file stays in the same directory.
func createLocalFile(dir *os.Root, name string, data []byte, mode os.FileMode) error {
	tmp := ".dbridge-" + rand.Text()
	f, err := dir.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer dir.Remove(tmp)
	_, writeErr := f.Write(data)
	chmodErr := f.Chmod(mode)
	closeErr := f.Close()
	if err := errors.Join(writeErr, chmodErr, closeErr); err != nil {
		return err
	}
	return dir.Link(tmp, name)
}

func readLocalFile(dir *os.Root, name string, max int64) ([]byte, os.FileInfo, error) {
	info, err := dir.Lstat(name)
	if err != nil {
		return nil, nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > max {
		return nil, nil, errors.New("expected a small regular local file")
	}
	f, err := dir.Open(name)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	actual, err := f.Stat()
	if err != nil || !os.SameFile(info, actual) {
		return nil, nil, errors.New("local file was replaced")
	}
	data, err := io.ReadAll(io.LimitReader(f, max+1))
	if int64(len(data)) > max {
		return nil, nil, errors.New("local file exceeds its maximum size")
	}
	return data, actual, err
}
