import React from 'react';
import { Segmented } from '../ui/Segmented';
import { useI18n } from '../../i18n/LanguageContext';
import { Language } from '../../i18n/translations';

export const LanguageSection: React.FC = () => {
  const { language, setLanguage, t } = useI18n();
  return (
    <section className="space-y-3">
      <h3 className="text-sm font-mono font-black text-[#f2efe6]">{t.shell.settings.language}</h3>
      <p className="text-xs font-mono text-[#a7a49c]">{t.languageModal.description}</p>
      <Segmented<Language>
        value={language}
        onChange={setLanguage}
        items={[
          { id: 'en', label: 'English' },
          { id: 'es', label: 'Español' },
        ]}
      />
      <p className="text-[10px] font-mono text-[#706e68]">{t.languageModal.autoDetectNotice}</p>
    </section>
  );
};
