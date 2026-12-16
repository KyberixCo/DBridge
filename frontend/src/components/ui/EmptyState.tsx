import React from 'react';

interface EmptyStateProps {
  icon?: React.ReactNode;
  title: string;
  description?: string;
  action?: React.ReactNode;
}

export const EmptyState: React.FC<EmptyStateProps> = ({ icon, title, description, action }) => (
  <div className="flex flex-col items-center justify-center text-center p-10 font-mono">
    {icon && <div className="text-fg-disabled mb-3">{icon}</div>}
    <h3 className="text-sm font-bold text-fg">{title}</h3>
    {description && <p className="text-xs text-fg-muted max-w-sm mt-1 leading-relaxed">{description}</p>}
    {action && <div className="mt-4">{action}</div>}
  </div>
);
