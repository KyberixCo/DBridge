import React from 'react';

interface PageHeaderProps {
  title: string;
  description?: string;
  actions?: React.ReactNode;
}

export const PageHeader: React.FC<PageHeaderProps> = ({ title, description, actions }) => (
  <div className="flex items-start justify-between gap-6 px-8 pt-6 pb-4 shrink-0">
    <div className="min-w-0">
      <h2 className="text-lg font-black font-mono text-[#f2efe6] tracking-tight">{title}</h2>
      {description && <p className="text-xs text-[#a7a49c] font-mono mt-1 max-w-2xl leading-relaxed">{description}</p>}
    </div>
    {actions && <div className="flex items-center gap-2 shrink-0">{actions}</div>}
  </div>
);
