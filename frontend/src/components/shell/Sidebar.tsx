import React from 'react';
import {
  LayoutDashboard,
  Database,
  TerminalSquare,
  Server,
  Brain,
  ScrollText,
  FolderGit2,
  FileCode,
  ShieldCheck,
  Activity,
  Settings,
} from '../../icons';
import { useI18n } from '../../i18n/LanguageContext';
import { PageId } from './nav';

interface SidebarProps {
  current: PageId;
  onNavigate: (page: PageId) => void;
  /** Context selector (Global / projects), rendered at the very top of the sidebar. */
  contextSlot?: React.ReactNode;
}

interface NavEntry {
  id: PageId;
  label: string;
  icon: React.ReactNode;
}

export const Sidebar: React.FC<SidebarProps> = ({ current, onNavigate, contextSlot }) => {
  const { t } = useI18n();
  const icon = 'w-4 h-4 shrink-0';

  const groups: { label?: string; items: NavEntry[] }[] = [
    { items: [{ id: 'overview', label: t.shell.nav.overview, icon: <LayoutDashboard className={icon} /> }] },
    {
      label: t.shell.nav.resources,
      items: [
        { id: 'databases', label: t.shell.nav.databases, icon: <Database className={icon} /> },
        { id: 'query', label: t.shell.nav.queryStudio, icon: <TerminalSquare className={icon} /> },
        { id: 'ssh', label: t.shell.nav.ssh, icon: <Server className={icon} /> },
        { id: 'code', label: t.code.nav, icon: <FileCode className={icon} /> },
      ],
    },
    {
      label: t.shell.nav.context,
      items: [
        { id: 'projects', label: t.shell.ctx.nav.projects, icon: <FolderGit2 className={icon} /> },
        { id: 'memory', label: t.shell.nav.memory, icon: <Brain className={icon} /> },
      ],
    },
    {
      label: t.shell.nav.governance,
      items: [
        { id: 'policies', label: t.shell.nav.policies, icon: <ShieldCheck className={icon} /> },
        { id: 'rules', label: t.shell.nav.rules, icon: <ScrollText className={icon} /> },
        { id: 'activity', label: t.shell.nav.activity, icon: <Activity className={icon} /> },
      ],
    },
  ];

  const renderItem = (item: NavEntry) => {
    const active = current === item.id;
    return (
      <button
        key={item.id}
        onClick={() => onNavigate(item.id)}
        aria-current={active ? 'page' : undefined}
        className={`w-full flex items-center gap-2.5 px-3 py-1.5 text-xs font-mono font-bold text-left border-l-2 transition-colors cursor-pointer ${
          active
            ? 'border-accent bg-surface-3 text-fg'
            : 'border-transparent text-fg-muted hover:text-fg hover:bg-surface-1'
        }`}
      >
        <span className={active ? 'text-accent' : ''}>{item.icon}</span>
        <span className="truncate">{item.label}</span>
      </button>
    );
  };

  return (
    <nav className="w-52 shrink-0 border-r border-border-subtle bg-surface-1 flex flex-col select-none">
      {/* Context selector slot  */}
      {contextSlot && <div data-slot="context-selector" className="p-3 border-b border-border-subtle">{contextSlot}</div>}

      <div className="flex-1 overflow-y-auto py-3 space-y-4">
        {groups.map((group, i) => (
          <div key={i}>
            {group.label && (
              <div className="px-4 pb-1 text-[10px] font-mono font-black uppercase tracking-[0.14em] text-fg-disabled">
                {group.label}
              </div>
            )}
            {group.items.map(renderItem)}
          </div>
        ))}
      </div>

      <div className="py-2 border-t border-border-subtle">
        {renderItem({ id: 'settings', label: t.shell.nav.settings, icon: <Settings className={icon} /> })}
      </div>
    </nav>
  );
};
