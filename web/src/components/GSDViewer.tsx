import { useState, useEffect } from 'preact/hooks';
import { showGSD, gsdSelectedFile, activeProject } from '../state';
import { getGSDFile } from '../api';
import { renderMarkdown } from '../lib/markdown';

/**
 * GSDViewer: markdown content pane rendered in #main alongside KanbanBoard.
 * Shown when showGSD.value === true; hidden otherwise.
 * Reads gsdSelectedFile signal (set by GSDPanel in Sidebar).
 *
 * Observability:
 *   document.getElementById('gsd-viewer').style.display → 'flex'/'none'
 *   gsdSelectedFile.value → currently selected file path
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

  function handleBack() {
    showGSD.value = false;
  }

  return (
    <div id="gsd-viewer" style={{ display: visible ? 'flex' : 'none' }}>
      <div id="gsd-viewer-bar">
        <button id="gsd-back-btn" class="gsd-back-btn" type="button" onClick={handleBack}>
          ← Board
        </button>
        {filePath && <span id="gsd-viewer-path">{filePath}</span>}
      </div>
      <div id="gsd-content">
        {loadError && (
          <div style={{ color: '#f66', padding: '8px' }}>{loadError}</div>
        )}
        {content !== null
          ? <div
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
