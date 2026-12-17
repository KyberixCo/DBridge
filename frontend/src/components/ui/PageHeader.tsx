import React from 'react';

interface PageHeaderProps {
  title: string;
  description?: string;
  actions?: React.ReactNode;
}

export const PageHeader: React.FC<PageHeaderProps> = ({ title, description, actions }) => (
  <div className="flex flex-wrap items-start justify-between gap-x-6 gap-y-3 px-8 pt-6 pb-4 shrink-0">
    <div className="min-w-0 flex-1 basis-[22rem]">
      <h2 className="text-lg font-black font-mono text-fg tracking-tight">{title}</h2>
      {description && <p className="text-xs text-fg-muted font-mono mt-1 max-w-2xl leading-relaxed">{description}</p>}
    </div>
    {actions && <div className="flex items-center gap-2 shrink-0">{actions}</div>}
  </div>
);
