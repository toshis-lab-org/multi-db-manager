<script lang="ts">
  import { browser } from '$app/environment';
  import { autocompletion } from '@codemirror/autocomplete';
  import { defaultKeymap, history, historyKeymap } from '@codemirror/commands';
  import {
    MySQL,
    PostgreSQL,
    SQLite,
    StandardSQL,
    sql,
    type SQLDialect,
    type SQLNamespace
  } from '@codemirror/lang-sql';
  import { foldGutter, indentOnInput, syntaxHighlighting, defaultHighlightStyle } from '@codemirror/language';
  import { Compartment, EditorState, Prec } from '@codemirror/state';
  import {
    drawSelection,
    dropCursor,
    EditorView,
    highlightActiveLineGutter,
    highlightSpecialChars,
    keymap,
    lineNumbers,
    rectangularSelection
  } from '@codemirror/view';
  import { onDestroy, onMount } from 'svelte';
  import { oneDark } from '@codemirror/theme-one-dark';
  import { t } from '$lib/i18n';
  import { theme } from '$lib/theme';

  export let value = '';
  export let driver = '';
  export let schema: SQLNamespace = {};
  export let onChange: (value: string) => void = () => {};
  export let onExecute: (sql: string) => void = () => {};
  export let onBlur: (value: string) => void = () => {};

  let editorElement: HTMLElement;
  let editorView: EditorView | null = null;
  let languageCompartment = new Compartment();
  let themeCompartment = new Compartment();

  export function executeCurrentQuery() {
    if (!editorView) {
      return;
    }
    onExecute(getExecutableSql(editorView));
  }

  $: if (editorView && value !== editorView.state.doc.toString()) {
    editorView.dispatch({
      changes: { from: 0, to: editorView.state.doc.length, insert: value }
    });
  }

  $: if (editorView) {
    editorView.dispatch({
      effects: languageCompartment.reconfigure(sqlExtension(driver, schema))
    });
  }

  $: if (editorView) {
    editorView.dispatch({
      effects: themeCompartment.reconfigure(editorTheme($theme === 'dark'))
    });
  }

  onMount(() => {
    if (!browser) {
      return;
    }

    editorView = new EditorView({
      parent: editorElement,
      state: EditorState.create({
        doc: value,
        extensions: [
          lineNumbers(),
          highlightActiveLineGutter(),
          highlightSpecialChars(),
          history(),
          foldGutter(),
          drawSelection(),
          dropCursor(),
          indentOnInput(),
          rectangularSelection(),
          syntaxHighlighting(defaultHighlightStyle, { fallback: true }),
          autocompletion(),
          keymap.of([...defaultKeymap, ...historyKeymap]),
          Prec.highest(
            keymap.of([
              {
                key: 'Mod-Enter',
                run: (view) => {
                  onExecute(getExecutableSql(view));
                  return true;
                }
              }
            ])
          ),
          EditorView.updateListener.of((update) => {
            if (update.docChanged) {
              value = update.state.doc.toString();
              onChange(value);
            }
          }),
          EditorView.domEventHandlers({
            blur: (_event, view) => {
              onBlur(view.state.doc.toString());
            }
          }),
          languageCompartment.of(sqlExtension(driver, schema)),
          themeCompartment.of(editorTheme($theme === 'dark'))
        ]
      })
    });
  });

  onDestroy(() => {
    editorView?.destroy();
  });

  function getExecutableSql(view: EditorView) {
    const selection = view.state.selection.main;
    if (!selection.empty) {
      return view.state.sliceDoc(selection.from, selection.to).trim();
    }

    const documentText = view.state.doc.toString();
    if (driver === 'mongodb') {
      return documentText.trim();
    }

    const statement = statementAtPosition(documentText, selection.head);
    if (statement) {
      return statement;
    }

    const shouldRunAll = window.confirm($t.sqlCurrentStatementNotFound);
    return shouldRunAll ? documentText.trim() : '';
  }

  function statementAtPosition(documentText: string, position: number) {
    const lineStart = documentText.lastIndexOf('\n', Math.max(0, position - 1)) + 1;
    const lineEndIndex = documentText.indexOf('\n', position);
    const lineEnd = lineEndIndex === -1 ? documentText.length : lineEndIndex;
    const lineText = documentText.slice(lineStart, lineEnd);
    const positionInLine = position - lineStart;
    const previousSemicolonInLine = lineText.lastIndexOf(';', Math.max(0, positionInLine - 1));

    if (
      previousSemicolonInLine !== -1 &&
      !lineText.slice(previousSemicolonInLine + 1).trim()
    ) {
      const statementEnd = lineStart + previousSemicolonInLine + 1;
      const statementStartSemicolon = documentText.lastIndexOf(';', statementEnd - 2);
      const statementStart = statementStartSemicolon === -1 ? 0 : statementStartSemicolon + 1;
      return documentText.slice(statementStart, statementEnd).trim();
    }

    const previousSemicolon = documentText.lastIndexOf(';', Math.max(0, position - 1));
    const nextSemicolon = documentText.indexOf(';', position);
    if (previousSemicolon === -1 && nextSemicolon === -1) {
      return '';
    }

    const start = previousSemicolon === -1 ? 0 : previousSemicolon + 1;
    const end = nextSemicolon === -1 ? documentText.length : nextSemicolon + 1;
    return documentText.slice(start, end).trim();
  }

  function sqlExtension(driverName: string, sqlSchema: SQLNamespace) {
    return sql({
      dialect: dialectForDriver(driverName),
      schema: sqlSchema,
      upperCaseKeywords: true
    });
  }

  function dialectForDriver(driverName: string): SQLDialect {
    switch (driverName) {
      case 'postgresql':
      case 'postgres':
        return PostgreSQL;
      case 'mysql':
        return MySQL;
      case 'sqlite':
      case 'sqlite3':
        return SQLite;
      default:
        return StandardSQL;
    }
  }

  function editorTheme(isDark: boolean) {
    return [
      isDark ? oneDark : [],
      EditorView.theme({
        '&': {
          width: '100%',
          height: '100%',
          color: 'var(--foreground)',
          backgroundColor: 'var(--background)',
          fontSize: '13px'
        },
        '.cm-scroller': {
          fontFamily:
            'ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, "Liberation Mono", monospace'
        },
        '.cm-content': {
          minHeight: '100%',
          padding: '10px 0'
        },
        '.cm-line': {
          padding: '0 12px'
        },
        '.cm-gutters': {
          borderRight: '1px solid var(--border)',
          backgroundColor: 'var(--muted)',
          color: 'var(--muted-foreground)'
        },
        '.cm-activeLineGutter, .cm-activeLine': {
          backgroundColor: 'var(--accent)'
        },
        '.cm-tooltip': {
          border: '1px solid var(--border)',
          backgroundColor: 'var(--popover)',
          color: 'var(--popover-foreground)'
        },
        '.cm-tooltip-autocomplete ul li[aria-selected]': {
          backgroundColor: 'var(--primary)',
          color: 'var(--primary-foreground)'
        }
      })
    ];
  }
</script>

<div bind:this={editorElement} class="sql-editor" aria-label="SQL editor"></div>

<style>
  .sql-editor {
    width: 100%;
    height: 100%;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
  }
</style>
