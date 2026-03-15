import { useState, useEffect } from 'preact/hooks';
import { showGSD, gsdSelectedFile, activeProject } from '../state';
import { getGSDFile } from '../api';
import { renderMarkdown } from '../lib/markdown';
import { JsonlViewer } from './JsonlViewer';
import './GSDViewer.css';

/**
 * GSDViewer: full-area markdown content pane, shown when GSD tab is active.
 * Layout: sidebar (280px fixed) + content area fills the rest of #main.
 * The sidebar handles file selection; this component renders the selected file.
 */
export function GSDViewer() {
  const [content, setContent] = useState<string | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);

  const visible = showGSD.value;
  const filePath = gsdSelectedFile.value;
  const project = activeProject.value ?? '';

  // Load file content when selection changes
  useEffect(() => {
    if (!filePath || !project) {
      setContent(null);
      return;
    }
    setLoadError(null);
    getGSDFile(project, filePath)
      .then(text => setContent(text))
      .catch(err => setLoadError(String(err)));
  }, [filePath, project]);

  if (!visible) return null;

  return (
    <div id="gsd-viewer">
      <div id="gsd-viewer-bar">
        {filePath
          ? <span id="gsd-viewer-path">{filePath}</span>
          : <span id="gsd-viewer-path" style={{ color: '#555' }}>No file selected</span>
        }
      </div>
      <div id="gsd-content">
        {loadError && (
          <div style={{ color: '#f66', padding: '8px' }}>{loadError}</div>
        )}
        {content !== null
          ? filePath?.endsWith('.jsonl')
            ? <JsonlViewer content={content} />
            : <div
                class="gsd-markdown"
                dangerouslySetInnerHTML={{ __html: renderMarkdown(content) }}
              />
          : !loadError && (
            <div style={{ color: '#666', fontSize: '14px' }}>
              {filePath ? 'Loading…' : 'Select a file from the sidebar to view its contents.'}
            </div>
          )
        }
      </div>
    </div>
  );
}
