import React, { useState, useEffect, useRef, useMemo } from 'react';
import {
  Play,
  Terminal,
  Database,
  Table,
  Copy,
  Check,
  Download,
  AlertCircle,
  RefreshCw,
  Loader2,
  ChevronRight,
  ChevronDown,
  FolderOpen,
  Save,
  FileCode,
  StepForward,
  Zap,
  Maximize2,
  Minimize2,
  Trash2,
} from 'lucide-react';
import { models } from '../../wailsjs/go/models';
import {
  ExecuteQuery,
  ExecutePLSQL,
  GetSchemaObjects,
  GetTableSchema,
  OpenSQLFile,
  SaveSQLFile,
} from '../../wailsjs/go/main/App';
import { useI18n } from '../i18n/LanguageContext';
import { Menu, SplitButton, MenuItem } from './ui/Menu';

export interface SQLStatement {
  index: number;
  text: string;
  rawText: string;
  start: number;
  end: number;
}

export function parseSQLStatements(sql: string): SQLStatement[] {
  const statements: SQLStatement[] = [];
  const len = sql.length;
  let i = 0;
  let stmtStart = 0;
  let inSingleQuote = false;
  let inDoubleQuote = false;
  let inLineComment = false;
  let inBlockComment = false;

  while (i < len) {
    const ch = sql[i];
    const next = i + 1 < len ? sql[i + 1] : '';

    if (inLineComment) {
      if (ch === '\n') {
        inLineComment = false;
      }
      i++;
      continue;
    }

    if (inBlockComment) {
      if (ch === '*' && next === '/') {
        inBlockComment = false;
        i += 2;
        continue;
      }
      i++;
      continue;
    }

    if (inSingleQuote) {
      if (ch === "'") {
        if (next === "'") {
          i += 2;
          continue;
        }
        inSingleQuote = false;
      }
      i++;
      continue;
    }

    if (inDoubleQuote) {
      if (ch === '"') {
        inDoubleQuote = false;
      }
      i++;
      continue;
    }

    if (ch === '-' && next === '-') {
      inLineComment = true;
      i += 2;
      continue;
    }
    if (ch === '/' && next === '*') {
      inBlockComment = true;
      i += 2;
      continue;
    }

    if (ch === "'") {
      inSingleQuote = true;
      i++;
      continue;
    }
    if (ch === '"') {
      inDoubleQuote = true;
      i++;
      continue;
    }

    let isDelimiter = false;
    let delimiterLen = 1;

    if (ch === ';') {
      isDelimiter = true;
      delimiterLen = 1;
    } else if (ch === '/') {
      let prevIdx = i - 1;
      let startOfLine = true;
      while (prevIdx >= stmtStart && sql[prevIdx] !== '\n') {
        if (sql[prevIdx] !== ' ' && sql[prevIdx] !== '\t' && sql[prevIdx] !== '\r') {
          startOfLine = false;
          break;
        }
        prevIdx--;
      }
      if (startOfLine) {
        let nextIdx = i + 1;
        let endOfLine = true;
        while (nextIdx < len && sql[nextIdx] !== '\n') {
          if (sql[nextIdx] !== ' ' && sql[nextIdx] !== '\t' && sql[nextIdx] !== '\r') {
            endOfLine = false;
            break;
          }
          nextIdx++;
        }
        if (endOfLine) {
          isDelimiter = true;
          delimiterLen = 1;
        }
      }
    }

    if (isDelimiter) {
      const rawText = sql.slice(stmtStart, i);
      const cleanText = rawText.trim().replace(/[;/]+$/, '').trim();
      if (cleanText.length > 0) {
        statements.push({
          index: statements.length,
          text: cleanText,
          rawText,
          start: stmtStart,
          end: i + delimiterLen,
        });
      }
      stmtStart = i + delimiterLen;
      i += delimiterLen;
      continue;
    }

    i++;
  }

  if (stmtStart < len) {
    const rawText = sql.slice(stmtStart);
    const cleanText = rawText.trim().replace(/[;/]+$/, '').trim();
    if (cleanText.length > 0) {
      statements.push({
        index: statements.length,
        text: cleanText,
        rawText,
        start: stmtStart,
        end: len,
      });
    }
  }

  return statements;
}

interface ScriptStepResult {
  id: number;
  sql: string;
  result?: models.QueryResult;
  error?: string;
}

interface QueryStudioTabProps {
  activeConnection: models.ConnectionProfile | null;
  connections: models.ConnectionProfile[];
  /** Same handler as "Set as active" in the Databases page. */
  onSelectConnection: (id: string) => Promise<void>;
  onGoToDatabases: () => void;
}

export const QueryStudioTab: React.FC<QueryStudioTabProps> = ({ activeConnection, connections, onSelectConnection, onGoToDatabases }) => {
  const { t } = useI18n();
  const [mode, setMode] = useState<'sql' | 'plsql'>('sql');
  const [sqlCode, setSqlCode] = useState<string>(
    'SELECT TABLE_NAME, NUM_ROWS, STATUS FROM USER_TABLES ORDER BY TABLE_NAME;\n\nSELECT USERNAME, ACCOUNT_STATUS, CREATED FROM USER_USERS;'
  );
  const [plsqlCode, setPlsqlCode] = useState<string>(
`DECLARE
  v_version VARCHAR2(100);
BEGIN
  SELECT BANNER INTO v_version FROM V$VERSION WHERE ROWNUM = 1;
  DBMS_OUTPUT.PUT_LINE('--- KYBERIX ORA_MCP / PLSQL OUTPUT ---');
  DBMS_OUTPUT.PUT_LINE('Oracle Database: ' || v_version);
  DBMS_OUTPUT.PUT_LINE('Timestamp: ' || TO_CHAR(SYSDATE, 'YYYY-MM-DD HH24:MI:SS'));
  DBMS_OUTPUT.PUT_LINE('Status: OK (Connected & Verified)');
END;`
  );

  const textareaRef = useRef<HTMLTextAreaElement>(null);
  const [cursorPos, setCursorPos] = useState<number>(0);

  // Script file tracking
  const [scriptFilePath, setScriptFilePath] = useState<string | null>(null);
  const [scriptFileName, setScriptFileName] = useState<string | null>(null);

  // Execution states
  const [isRunning, setIsRunning] = useState(false);
  const [queryResult, setQueryResult] = useState<models.QueryResult | null>(null);
  const [plsqlResult, setPlsqlResult] = useState<models.PLSQLResult | null>(null);
  const [errorMsg, setErrorMsg] = useState<string>('');

  // Stepped / Script results tracking
  const [scriptResults, setScriptResults] = useState<ScriptStepResult[]>([]);
  const [activeResultTab, setActiveResultTab] = useState<number>(0);

  // Schema exploration sidebar state
  const [schema, setSchema] = useState<models.SchemaInfo | null>(null);
  const [loadingSchema, setLoadingSchema] = useState(false);
  const [searchTerm, setSearchTerm] = useState('');
  const [selectedTable, setSelectedTable] = useState<string | null>(null);
  const [tableColumns, setTableColumns] = useState<models.ColumnInfo[]>([]);
  const [loadingCols, setLoadingCols] = useState(false);
  const [isCopied, setIsCopied] = useState(false);
  const [hasSelection, setHasSelection] = useState<boolean>(false);
  const [isExpandedEditor, setIsExpandedEditor] = useState<boolean>(false);

  // Parse SQL statements for step-by-step execution
  const statements = useMemo(() => parseSQLStatements(sqlCode), [sqlCode]);

  // Find statement at current cursor position
  const currentStmt = useMemo(() => {
    if (statements.length === 0) return null;
    const found = statements.find((s) => cursorPos >= s.start && cursorPos <= s.end);
    if (found) return found;
    if (cursorPos < statements[0].start) return statements[0];
    return statements[statements.length - 1];
  }, [statements, cursorPos]);

  const updateCursorPos = () => {
    if (textareaRef.current) {
      const start = textareaRef.current.selectionStart || 0;
      const end = textareaRef.current.selectionEnd || 0;
      setCursorPos(start);
      setHasSelection(end > start);
    }
  };

  const cursorLineCol = useMemo(() => {
    const currentCode = mode === 'sql' ? sqlCode : plsqlCode;
    const textBefore = currentCode.slice(0, cursorPos);
    const lines = textBefore.split('\n');
    const line = lines.length;
    const col = lines[lines.length - 1].length + 1;
    return { line, col };
  }, [cursorPos, sqlCode, plsqlCode, mode]);

  const selectStatement = (stmt: SQLStatement) => {
    if (textareaRef.current) {
      textareaRef.current.focus();
      textareaRef.current.setSelectionRange(stmt.start, stmt.end);
      setCursorPos(stmt.start);
    }
  };

  // Load schema when active connection changes
  useEffect(() => {
    if (activeConnection) {
      loadSchema();
    } else {
      setSchema(null);
    }
  }, [activeConnection?.id]);

  const loadSchema = async () => {
    if (!activeConnection) return;
    setLoadingSchema(true);
    try {
      const res = await GetSchemaObjects(activeConnection.id);
      setSchema(res);
    } catch (err: any) {
      console.error('Error fetching schema:', err);
    } finally {
      setLoadingSchema(false);
    }
  };

  const handleSelectTable = async (tbl: string) => {
    setSelectedTable(tbl);
    if (!activeConnection) return;
    setLoadingCols(true);
    try {
      const cols = await GetTableSchema(activeConnection.id, tbl);
      setTableColumns(cols || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoadingCols(false);
    }
  };

  // Open .sql file dialog
  const handleOpenScript = async () => {
    try {
      const res = await OpenSQLFile();
      if (res && res.content !== undefined) {
        setSqlCode(res.content);
        setScriptFilePath(res.path || '');
        setScriptFileName(res.name || '');
        setScriptResults([]);
        setQueryResult(null);
        setErrorMsg('');
        setCursorPos(0);
      }
    } catch (err: any) {
      setErrorMsg(err?.message || String(err));
    }
  };

  // Save .sql file dialog
  const handleSaveScript = async (saveAs: boolean = false) => {
    try {
      const targetPath = saveAs ? '' : (scriptFilePath || '');
      const res = await SaveSQLFile(targetPath, sqlCode);
      if (res && res.path) {
        setScriptFilePath(res.path);
        setScriptFileName(res.name);
      }
    } catch (err: any) {
      setErrorMsg(err?.message || String(err));
    }
  };

  // Execute Current Statement or Selected Text
  const handleExecuteCurrent = async () => {
    if (!activeConnection) {
      setErrorMsg(t.queryStudio.noActiveDb);
      return;
    }

    if (mode === 'plsql') {
      setIsRunning(true);
      setErrorMsg('');
      setPlsqlResult(null);
      try {
        const res = await ExecutePLSQL(activeConnection.id, plsqlCode);
        if (res.error) {
          setErrorMsg(res.error);
        }
        setPlsqlResult(res);
      } catch (err: any) {
        setErrorMsg(err?.message || String(err));
      } finally {
        setIsRunning(false);
      }
      return;
    }

    // SQL Mode
    let targetSql = '';
    const selectedText = textareaRef.current
      ? textareaRef.current.value.substring(textareaRef.current.selectionStart, textareaRef.current.selectionEnd).trim()
      : '';

    if (selectedText.length > 0) {
      targetSql = selectedText;
    } else if (currentStmt) {
      targetSql = currentStmt.text;
    } else {
      targetSql = sqlCode;
    }

    const cleanSql = targetSql.trim().replace(/[;/]+$/, '').trim();
    if (!cleanSql) return;

    setIsRunning(true);
    setErrorMsg('');
    setQueryResult(null);

    try {
      const res = await ExecuteQuery(activeConnection.id, cleanSql, 500);
      if (res.error) {
        setErrorMsg(res.error);
        setScriptResults([{ id: 1, sql: cleanSql, error: res.error }]);
      } else {
        setQueryResult(res);
        setScriptResults([{ id: 1, sql: cleanSql, result: res }]);
      }
      setActiveResultTab(0);
    } catch (err: any) {
      setErrorMsg(err?.message || String(err));
    } finally {
      setIsRunning(false);
    }
  };

  // Execute Step and Advance to next statement
  const handleExecuteStepAndAdvance = async () => {
    if (!activeConnection) {
      setErrorMsg(t.queryStudio.noActiveDb);
      return;
    }

    const stmtToRun = currentStmt || (statements.length > 0 ? statements[0] : null);
    if (!stmtToRun) {
      await handleExecuteCurrent();
      return;
    }

    const cleanSql = stmtToRun.text.trim().replace(/[;/]+$/, '').trim();
    if (!cleanSql) return;

    setIsRunning(true);
    setErrorMsg('');
    setQueryResult(null);

    try {
      const res = await ExecuteQuery(activeConnection.id, cleanSql, 500);
      const stepIndex = stmtToRun.index;

      if (res.error) {
        setErrorMsg(res.error);
        setScriptResults((prev) => {
          const next = [...prev];
          next[stepIndex] = { id: stepIndex + 1, sql: cleanSql, error: res.error };
          return next;
        });
      } else {
        setQueryResult(res);
        setScriptResults((prev) => {
          const next = [...prev];
          next[stepIndex] = { id: stepIndex + 1, sql: cleanSql, result: res };
          return next;
        });
      }
      setActiveResultTab(stepIndex);

      // Advance cursor to next statement if available
      const nextIndex = stmtToRun.index + 1;
      if (nextIndex < statements.length) {
        selectStatement(statements[nextIndex]);
      }
    } catch (err: any) {
      setErrorMsg(err?.message || String(err));
    } finally {
      setIsRunning(false);
    }
  };

  // Execute Entire Script Sequentially
  const handleExecuteAllScript = async () => {
    if (!activeConnection) {
      setErrorMsg(t.queryStudio.noActiveDb);
      return;
    }

    if (statements.length === 0) {
      await handleExecuteCurrent();
      return;
    }

    setIsRunning(true);
    setErrorMsg('');
    setQueryResult(null);

    const results: ScriptStepResult[] = [];

    try {
      for (let i = 0; i < statements.length; i++) {
        const stmt = statements[i];
        const cleanSql = stmt.text.trim().replace(/[;/]+$/, '').trim();
        if (!cleanSql) continue;

        try {
          const res = await ExecuteQuery(activeConnection.id, cleanSql, 500);
          if (res.error) {
            results.push({ id: i + 1, sql: cleanSql, error: res.error });
          } else {
            results.push({ id: i + 1, sql: cleanSql, result: res });
          }
        } catch (stepErr: any) {
          results.push({ id: i + 1, sql: cleanSql, error: stepErr?.message || String(stepErr) });
        }
      }

      setScriptResults(results);

      // Display the first result or first error
      if (results.length > 0) {
        const firstActive = results[0];
        setActiveResultTab(0);
        if (firstActive.result) {
          setQueryResult(firstActive.result);
        }
        if (firstActive.error) {
          setErrorMsg(firstActive.error);
        }
      }
    } catch (err: any) {
      setErrorMsg(err?.message || String(err));
    } finally {
      setIsRunning(false);
    }
  };

  // Keyboard shortcuts: Cmd/Ctrl + Enter (Current) or Cmd/Ctrl + Shift + Enter (All)
  const handleKeyDown = (e: React.KeyboardEvent) => {
    if ((e.metaKey || e.ctrlKey) && e.key === 'Enter') {
      e.preventDefault();
      if (e.shiftKey && mode === 'sql') {
        handleExecuteAllScript();
      } else {
        handleExecuteCurrent();
      }
    }
  };

  const handleSelectResultTab = (index: number) => {
    setActiveResultTab(index);
    const item = scriptResults[index];
    if (item) {
      setQueryResult(item.result || null);
      setErrorMsg(item.error || '');
    }
  };

  const handleExportCSV = () => {
    if (!queryResult || !queryResult.rows || queryResult.rows.length === 0) return;
    const cols = queryResult.columns;
    const header = cols.join(',');
    const rows = queryResult.rows.map((row) =>
      cols
        .map((c) => {
          const val = row[c] === null || row[c] === undefined ? '' : String(row[c]);
          return `"${val.replace(/"/g, '""')}"`;
        })
        .join(',')
    );
    const csvContent = 'data:text/csv;charset=utf-8,' + [header, ...rows].join('\n');
    const encodedUri = encodeURI(csvContent);
    const link = document.createElement('a');
    link.setAttribute('href', encodedUri);
    link.setAttribute('download', `query_result_${Date.now()}.csv`);
    document.body.appendChild(link);
    link.click();
    document.body.removeChild(link);
  };

  const copyResults = () => {
    if (queryResult) {
      navigator.clipboard.writeText(JSON.stringify(queryResult.rows, null, 2));
      setIsCopied(true);
      setTimeout(() => setIsCopied(false), 2000);
    }
  };

  const filteredTables =
    schema?.tables.filter((t) => t.toLowerCase().includes(searchTerm.toLowerCase())) || [];

  return (
    <div className="h-full flex flex-row overflow-hidden bg-bg">
      {/* Left Sidebar: Schema Explorer */}
      <div className="w-64 border-r border-border bg-surface-1 flex flex-col shrink-0">
        <div className="p-3 border-b border-border flex items-center justify-between">
          <div className="flex items-center gap-1.5">
            <span className="eyebrow text-[10px]">{t.queryStudio.schemaTitle}</span>
          </div>
          <button
            onClick={loadSchema}
            disabled={loadingSchema || !activeConnection}
            className="text-fg-muted hover:text-fg transition-colors cursor-pointer"
            title={t.queryStudio.loadingSchema}
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loadingSchema ? 'animate-spin' : ''}`} />
          </button>
        </div>

        <div className="p-2 border-b border-border">
          <input
            type="text"
            value={searchTerm}
            onChange={(e) => setSearchTerm(e.target.value)}
            placeholder={t.queryStudio.searchSchemaPlaceholder}
            className="w-full bg-surface-2 border border-border px-2 py-1 text-xs text-fg font-mono focus:border-accent focus:outline-none"
          />
        </div>

        {/* Tables list */}
        <div className="flex-1 overflow-y-auto p-1 font-mono text-xs divide-y divide-border/40">
          {!activeConnection ? (
            <div className="p-4 text-center text-fg-muted text-[11px]">
              {t.queryStudio.emptySchema}
            </div>
          ) : loadingSchema ? (
            <div className="p-4 flex items-center justify-center gap-2 text-fg-muted text-xs">
              <Loader2 className="w-3.5 h-3.5 animate-spin text-accent" />
              <span>{t.queryStudio.loadingSchema}</span>
            </div>
          ) : filteredTables.length === 0 ? (
            <div className="p-4 text-center text-fg-muted text-[11px]">
              {t.queryStudio.emptySchema}
            </div>
          ) : (
            filteredTables.map((tbl) => {
              const isSelected = selectedTable === tbl;
              return (
                <div key={tbl}>
                  <button
                    onClick={() => handleSelectTable(tbl)}
                    className={`w-full text-left px-2 py-1.5 flex items-center justify-between transition-colors cursor-pointer ${
                      isSelected
                        ? 'bg-surface-3 text-accent font-bold border-l-2 border-accent'
                        : 'text-fg hover:bg-surface-2'
                    }`}
                  >
                    <div className="flex items-center gap-1.5 truncate">
                      <Table className="w-3 h-3 text-fg-muted shrink-0" />
                      <span className="truncate">{tbl}</span>
                    </div>
                    {isSelected ? (
                      <ChevronDown className="w-3 h-3 shrink-0" />
                    ) : (
                      <ChevronRight className="w-3 h-3 shrink-0 opacity-40" />
                    )}
                  </button>

                  {/* Expanded Columns Details */}
                  {isSelected && (
                    <div className="bg-bg p-2 border-y border-border space-y-1.5">
                      <div className="flex items-center gap-1 mb-1">
                        <button
                          onClick={() => {
                            setMode('sql');
                            setSqlCode(`SELECT * FROM ${tbl} FETCH FIRST 50 ROWS ONLY;`);
                          }}
                          className="text-[10px] text-accent hover:underline font-bold"
                        >
                          [ SELECT * (50) ]
                        </button>
                      </div>

                      {loadingCols ? (
                        <div className="text-[10px] text-fg-muted flex items-center gap-1">
                          <Loader2 className="w-2.5 h-2.5 animate-spin" />
                          <span>Leyendo columnas...</span>
                        </div>
                      ) : (
                        <div className="space-y-1 max-h-40 overflow-y-auto">
                          {tableColumns.map((c) => (
                            <div
                              key={c.name}
                              className="flex items-center justify-between text-[10px]"
                            >
                              <span
                                className={
                                  c.isPrimaryKey ? 'text-warn font-bold' : 'text-fg'
                                }
                              >
                                {c.isPrimaryKey && '🔑 '}
                                {c.name}
                              </span>
                              <span className="text-fg-muted">{c.dataType}</span>
                            </div>
                          ))}
                        </div>
                      )}
                    </div>
                  )}
                </div>
              );
            })
          )}
        </div>
      </div>

      {/* Main Studio Area */}
      <div className="flex-1 flex flex-col overflow-hidden">
        {/* Editor toolbar */}
        <div className="flex flex-wrap items-center justify-between gap-3 px-3 py-1.5 bg-surface-1 border-b border-border-subtle select-none">
          <div className="flex items-center gap-3">
            {/* Connection selector (same flow as "Set as active") */}
            <select
              value={activeConnection?.id || ''}
              onChange={(e) => {
                if (e.target.value === '__new') onGoToDatabases();
                else if (e.target.value) onSelectConnection(e.target.value);
              }}
              title={t.shell.query.connection}
              className="bg-surface-1 border border-border px-2 py-1 text-xs font-mono text-fg focus:border-accent focus:outline-none cursor-pointer max-w-[220px]"
            >
              {!activeConnection && <option value="">{t.shell.query.selectConnection}</option>}
              {connections.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
              <option value="__new">{t.shell.query.manageConnections}</option>
            </select>

            {/* Segmented control for SQL / PL/SQL */}
            <div className="inline-flex border border-border">
              <button
                type="button"
                onClick={() => setMode('sql')}
                className={`px-3 py-1 text-xs font-mono font-bold flex items-center gap-1.5 transition-colors cursor-pointer ${
                  mode === 'sql' ? 'bg-accent text-fg-on-accent' : 'text-fg-muted hover:text-fg'
                }`}
                title={t.queryStudio.tabSql}
              >
                <Database className="w-3.5 h-3.5 shrink-0" />
                <span>SQL</span>
              </button>
              <button
                type="button"
                onClick={() => setMode('plsql')}
                className={`px-3 py-1 text-xs font-mono font-bold flex items-center gap-1.5 transition-colors cursor-pointer ${
                  mode === 'plsql' ? 'bg-accent-2 text-fg-on-accent' : 'text-fg-muted hover:text-fg'
                }`}
                title={t.queryStudio.tabPlsql}
              >
                <Terminal className="w-3.5 h-3.5 shrink-0" />
                <span>PL/SQL</span>
              </button>
            </div>

            {/* File menu (SQL mode only) */}
            {mode === 'sql' && (
              <div className="flex items-center gap-2">
                <Menu
                  label={
                    <>
                      <FileCode className="w-3.5 h-3.5 text-accent" />
                      <span className="max-w-[160px] truncate">{scriptFileName || t.shell.query.file}</span>
                    </>
                  }
                  title={scriptFilePath || t.queryStudio.noFileLoaded}
                  align="left"
                  items={[
                    { id: 'open', label: t.queryStudio.openScriptBtn, icon: <FolderOpen className="w-3.5 h-3.5" />, onSelect: handleOpenScript },
                    { id: 'save', label: t.queryStudio.saveScriptBtn, icon: <Save className="w-3.5 h-3.5" />, onSelect: () => handleSaveScript(false) },
                    {
                      id: 'saveAs',
                      label: t.queryStudio.saveAsScriptBtn,
                      icon: <Save className="w-3.5 h-3.5" />,
                      disabled: !scriptFilePath,
                      onSelect: () => handleSaveScript(true),
                    },
                  ]}
                />
              </div>
            )}
          </div>

          {/* Run: one split button */}
          <SplitButton
            disabled={isRunning || !activeConnection}
            onClick={handleExecuteCurrent}
            title="Cmd/Ctrl + Enter"
            moreLabel={t.shell.query.moreRunOptions}
            items={
              mode === 'sql'
                ? ([
                    {
                      id: 'step',
                      label: t.queryStudio.runStepBtn,
                      hint: t.shell.query.stepHint,
                      icon: <StepForward className="w-3.5 h-3.5" />,
                      disabled: statements.length === 0,
                      onSelect: handleExecuteStepAndAdvance,
                    },
                    {
                      id: 'script',
                      label: t.queryStudio.runScriptBtn,
                      hint: '⌘⇧↵',
                      icon: <Zap className="w-3.5 h-3.5" />,
                      disabled: statements.length === 0,
                      onSelect: handleExecuteAllScript,
                    },
                  ] as MenuItem[])
                : []
            }
            label={
              isRunning ? (
                <>
                  <Loader2 className="w-3.5 h-3.5 animate-spin" />
                  <span>{t.queryStudio.runningBtn}</span>
                </>
              ) : (
                <>
                  <Play className="w-3.5 h-3.5 fill-current" />
                  <span>
                    {mode === 'sql' ? (hasSelection ? t.queryStudio.runSelectionBtn : t.queryStudio.runCurrentBtn) : t.queryStudio.runPlsqlBtn}
                  </span>
                  <span className="text-[10px] opacity-60">⌘↵</span>
                </>
              )
            }
          />
        </div>

        {/* Code Editor Panel */}
        <div
          className={`${
            isExpandedEditor ? 'h-80' : 'h-48'
          } bg-bg relative flex transition-all duration-150`}
        >
          <textarea
            ref={textareaRef}
            value={mode === 'sql' ? sqlCode : plsqlCode}
            onChange={(e) => {
              if (mode === 'sql') setSqlCode(e.target.value);
              else setPlsqlCode(e.target.value);
              updateCursorPos();
            }}
            onClick={updateCursorPos}
            onKeyUp={updateCursorPos}
            onSelect={updateCursorPos}
            onKeyDown={handleKeyDown}
            placeholder={
              mode === 'sql'
                ? 'SELECT * FROM ...;\nSELECT * FROM ...;'
                : 'BEGIN\n  DBMS_OUTPUT.PUT_LINE(...);\nEND;'
            }
            className="w-full h-full p-3.5 font-mono text-xs text-fg bg-transparent resize-none focus:outline-none leading-relaxed selection:bg-accent selection:text-fg-on-accent"
            spellCheck={false}
          />
        </div>

        {/* Tactical Editor Status Bar */}
        <div className="bg-surface-1 border-y border-border px-3 py-1 flex items-center justify-between text-[10px] font-mono text-fg-muted select-none">
          {/* Left: Position & Statement context */}
          <div className="flex items-center gap-3">
            <span>{t.queryStudio.cursorPos(cursorLineCol.line, cursorLineCol.col)}</span>
            <span className="text-fg-disabled">|</span>
            {mode === 'sql' && (
              <>
                <span>{t.queryStudio.statementsDetected(statements.length)}</span>
                {statements.length > 0 && currentStmt && (
                  <span className="px-1.5 py-0.2 bg-surface-3 border border-border text-accent font-bold">
                    {t.queryStudio.statementCounter(currentStmt.index + 1, statements.length)}
                  </span>
                )}
              </>
            )}
          </div>

          {/* Right: Quick actions & resize */}
          <div className="flex items-center gap-3">
            <span className="text-fg-subtle hidden sm:inline">
              {t.queryStudio.shortcutHint}
            </span>
            <span className="text-fg-disabled hidden sm:inline">|</span>
            <button
              type="button"
              onClick={() => {
                if (mode === 'sql') setSqlCode('');
                else setPlsqlCode('');
              }}
              className="text-fg-muted hover:text-danger-soft transition-colors cursor-pointer"
              title={t.shell.query.clearEditor}
            >
              {t.queryStudio.clearBuffer}
            </button>
            <span className="text-fg-disabled">|</span>
            <button
              type="button"
              onClick={() => setIsExpandedEditor(!isExpandedEditor)}
              className="text-fg-muted hover:text-accent transition-colors cursor-pointer flex items-center gap-1"
              title={isExpandedEditor ? t.shell.query.shrinkEditor : t.shell.query.expandEditor}
            >
              {isExpandedEditor ? (
                <Minimize2 className="w-3 h-3" />
              ) : (
                <Maximize2 className="w-3 h-3" />
              )}
            </button>
          </div>
        </div>

        {/* Multi-Query Stepped Results Tab Bar */}
        {mode === 'sql' && scriptResults.length > 1 && (
          <div className="flex items-center gap-1 px-3 py-1.5 bg-surface-1 border-b border-border overflow-x-auto">
            <span className="text-[10px] font-mono text-fg-muted uppercase font-bold shrink-0 mr-2">
              {t.queryStudio.scriptResultsTitle}:
            </span>
            {scriptResults.map((item, idx) => {
              const isSelected = activeResultTab === idx;
              const hasError = !!item.error;
              return (
                <button
                  key={idx}
                  onClick={() => handleSelectResultTab(idx)}
                  className={`px-2.5 py-1 text-[11px] font-mono flex items-center gap-1.5 border transition-colors cursor-pointer shrink-0 ${
                    isSelected
                      ? hasError
                        ? 'border-danger bg-danger/20 text-danger-soft font-bold'
                        : 'border-accent bg-accent/10 text-accent font-bold'
                      : hasError
                      ? 'border-border bg-surface-2 text-danger-soft/70 hover:border-danger'
                      : 'border-border bg-surface-2 text-fg-muted hover:text-fg'
                  }`}
                >
                  <span>STMT #{item.id}</span>
                  {hasError ? (
                    <span className="text-[9px] px-1 bg-danger text-fg-on-danger font-black">ERR</span>
                  ) : item.result ? (
                    <span className="text-[9px] px-1 bg-accent-surface text-accent border border-accent/40">
                      {item.result.rowCount}r ({item.result.executionMs}ms)
                    </span>
                  ) : null}
                </button>
              );
            })}
          </div>
        )}

        {/* Execution Output Header */}
        <div className="flex items-center justify-between px-4 py-2 bg-surface-1 border-b border-border text-xs font-mono">
          <div className="flex items-center gap-3">
            <span className="eyebrow text-[10px]">
              {mode === 'sql' ? '// SQL_OUTPUT' : `// ${t.queryStudio.plsqlConsoleTitle}`}
            </span>

            {queryResult && (
              <span className="px-2 py-0.5 bg-surface-2 border border-accent text-accent text-[10px] font-bold">
                {t.queryStudio.executionTelemetry(queryResult.rowCount, queryResult.executionMs)}
              </span>
            )}

            {plsqlResult && (
              <span
                className={`px-2 py-0.5 border text-[10px] font-bold ${
                  plsqlResult.success
                    ? 'border-accent bg-surface-2 text-accent'
                    : 'border-danger bg-surface-2 text-danger-soft'
                }`}
              >
                {plsqlResult.success
                  ? t.queryStudio.plsqlSuccess(plsqlResult.executionMs)
                  : t.common.error}
              </span>
            )}
          </div>

          {/* Action buttons (Copy / CSV / Clear Console) */}
          <div className="flex items-center gap-2">
            {mode === 'plsql' && plsqlResult && (
              <button
                type="button"
                onClick={() => setPlsqlResult(null)}
                className="brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px] flex items-center gap-1.5"
                title={t.queryStudio.clearConsole}
              >
                <Trash2 className="w-3 h-3 text-fg-muted" />
                <span>{t.queryStudio.clearConsole}</span>
              </button>
            )}

            {queryResult && queryResult.rows && queryResult.rows.length > 0 && (
              <>
                <button
                  type="button"
                  onClick={copyResults}
                  className="brutal-button brutal-button--ghost py-0.5 px-2 min-h-[26px] text-[10px] flex items-center gap-1.5"
                  title="Copy JSON"
                >
                  {isCopied ? (
                    <Check className="w-3 h-3 text-accent" />
                  ) : (
                    <Copy className="w-3 h-3" />
                  )}
                  <span>{isCopied ? t.common.copied : 'JSON'}</span>
                </button>
                <button
                  type="button"
                  onClick={handleExportCSV}
                  className="brutal-button brutal-button--acid py-0.5 px-2 min-h-[26px] text-[10px] flex items-center gap-1.5 font-black"
                  title={t.queryStudio.exportCsvBtn}
                >
                  <Download className="w-3 h-3" />
                  <span>{t.queryStudio.exportCsvBtn}</span>
                </button>
              </>
            )}
          </div>
        </div>

        {/* Error Alert Display */}
        {errorMsg && (
          <div className="p-3 bg-danger/10 border-b border-danger text-danger-soft font-mono text-xs flex items-start gap-2">
            <AlertCircle className="w-4 h-4 shrink-0 mt-0.5" />
            <div>
              <div className="font-bold text-[11px] tracking-wider uppercase">
                {t.common.error}
              </div>
              <div className="text-xs whitespace-pre-wrap mt-0.5">{errorMsg}</div>
            </div>
          </div>
        )}

        {/* Results Viewer Area */}
        <div className="flex-1 overflow-auto bg-bg relative">
          {mode === 'sql' ? (
            /* Tabular Grid View */
            queryResult && queryResult.rows && queryResult.rows.length > 0 ? (
              <table className="w-full text-left font-mono text-xs border-collapse">
                <thead className="bg-surface-1 sticky top-0 z-10 border-b border-border">
                  <tr>
                    <th className="py-2 px-3 text-fg-muted text-[10px] uppercase font-bold border-r border-border w-12 text-center">
                      #
                    </th>
                    {queryResult.columns.map((col) => (
                      <th
                        key={col}
                        className="py-2 px-3 text-fg text-[11px] font-bold border-r border-border whitespace-nowrap"
                      >
                        {col}
                      </th>
                    ))}
                  </tr>
                </thead>
                <tbody className="divide-y divide-border/50">
                  {queryResult.rows.map((row, idx) => (
                    <tr key={idx} className="hover:bg-surface-2 transition-colors">
                      <td className="py-1.5 px-3 text-fg-muted text-[10px] border-r border-border text-center select-none">
                        {idx + 1}
                      </td>
                      {queryResult.columns.map((col) => (
                        <td
                          key={col}
                          className="py-1.5 px-3 text-fg border-r border-border/40 whitespace-nowrap max-w-xs truncate"
                        >
                          {row[col] === null || row[col] === undefined ? (
                            <span className="text-fg-muted italic">null</span>
                          ) : (
                            String(row[col])
                          )}
                        </td>
                      ))}
                    </tr>
                  ))}
                </tbody>
              </table>
            ) : !isRunning && !errorMsg ? (
              <div className="h-full flex flex-col items-center justify-center text-fg-muted font-mono text-xs p-6 text-center">
                <Database className="w-8 h-8 text-fg-disabled mb-2" />
                <span>{t.queryStudio.emptyResults}</span>
              </div>
            ) : null
          ) : (
            /* PL/SQL Terminal Screen (DBMS_OUTPUT) */
            <div className="h-full bg-bg p-4 font-mono text-xs overflow-auto scanlines text-accent">
              {plsqlResult ? (
                <div className="space-y-1">
                  <div className="text-fg-muted pb-2 border-b border-border">
                    [DBMS_OUTPUT // {plsqlResult.output.length} LINES]
                  </div>
                  {plsqlResult.output.length === 0 ? (
                    <div className="text-fg-muted italic py-2">
                      ({t.queryStudio.noDbmsOutput})
                    </div>
                  ) : (
                    plsqlResult.output.map((line, idx) => (
                      <div key={idx} className="leading-relaxed whitespace-pre-wrap">
                        <span className="text-fg-muted select-none mr-2">
                          {String(idx + 1).padStart(3, '0')}:
                        </span>
                        <span>{line}</span>
                      </div>
                    ))
                  )}
                  {plsqlResult.rowsAffected > 0 && (
                    <div className="text-accent-2 pt-2 border-t border-border">
                      Rows affected: {plsqlResult.rowsAffected}
                    </div>
                  )}
                </div>
              ) : !isRunning && !errorMsg ? (
                <div className="h-full flex flex-col items-center justify-center text-fg-muted text-xs text-center">
                  <Terminal className="w-8 h-8 text-fg-disabled mb-2" />
                  <span>{t.queryStudio.tabPlsql}</span>
                </div>
              ) : null}
            </div>
          )}
        </div>
      </div>
    </div>
  );
};
