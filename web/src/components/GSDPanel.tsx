import { useState, useEffect } from 'preact/hooks';
import { activeProject, showGSD, gsdSelectedFile } from '../state';
import { getGSDFiles, getGSDStructure } from '../api';
import type { TreeNode, GSDStructure } from '../types';
import './GSDPanel.css';

/**
 * GSDPanel: file tree + milestone/slice structure nav, rendered inside #gsd-panel in Sidebar.
 * Clicking a file sets gsdSelectedFile signal → GSDViewer in #main loads and shows content.
 *
 * Loads on mount or when showGSD transitions to true.
 *
 * Observability:
 *   gsdSelectedFile.value → current file path highlighted in tree
 *   document.querySelectorAll('.gsd-tree-file') → file count in tree
 */

interface TreeItemProps {
  node: TreeNode;
  depth: number;
  activePath: string | null;
  onFileClick: (path: string) => void;
}

function TreeItem({ node, depth, activePath, onFileClick }: TreeItemProps) {
  const [open, setOpen] = useState(depth === 0);

  if (node.type === 'dir') {
    return (
      <div>
        <div
          class="gsd-tree-dir"
          style={{ paddingLeft: `${depth * 12 + 8}px` }}
          onClick={() => setOpen(o => !o)}
        >
          {open ? '▾' : '▸'} {node.name}/
        </div>
        {open && node.children?.map(child => (
          <TreeItem
            key={child.path}
            node={child}
            depth={depth + 1}
            activePath={activePath}
            onFileClick={onFileClick}
          />
        ))}
      </div>
    );
  }

  return (
    <div
      class={`gsd-tree-file${activePath === node.path ? ' active' : ''}`}
      style={{ paddingLeft: `${depth * 12 + 8}px` }}
      onClick={() => onFileClick(node.path)}
    >
      {node.name}
    </div>
  );
}

export function GSDPanel() {
  const [tree, setTree] = useState<TreeNode[]>([]);
  const [structure, setStructure] = useState<GSDStructure | null>(null);
  const [loadError, setLoadError] = useState<string | null>(null);

  const visible = showGSD.value;
  const project = activeProject.value ?? '';
  const activePath = gsdSelectedFile.value;

  // Load tree + structure when GSD tab is activated
  useEffect(() => {
    if (!visible || !project) return;
    setLoadError(null);
    Promise.all([
      getGSDFiles(project).then(r => setTree(r.tree)).catch(err => { setLoadError(String(err)); }),
      getGSDStructure(project).then(s => setStructure(s)).catch(() => {}),
    ]);
  }, [visible, project]);

  function handleFileClick(path: string) {
    gsdSelectedFile.value = path;
  }

  return (
    <>
      {loadError && (
        <div style={{ color: '#f66', padding: '8px', fontSize: '12px' }}>{loadError}</div>
      )}

      <div id="gsd-tree">
        <div style={{ padding: '6px 8px', fontSize: '11px', color: '#666', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
          Files
        </div>
        {tree.map(node => (
          <TreeItem
            key={node.path}
            node={node}
            depth={0}
            activePath={activePath}
            onFileClick={handleFileClick}
          />
        ))}
      </div>

      {structure && (
        <div id="gsd-structure">
          <div style={{ padding: '6px 8px', fontSize: '11px', color: '#666', textTransform: 'uppercase', letterSpacing: '0.05em' }}>
            Structure
          </div>
          {structure.milestones.map(m => (
            <div key={m.id} class="gsd-struct-milestone">
              <div style={{ fontWeight: 600 }}>{m.id}: {m.title}</div>
              {m.slices.map(s => (
                <div
                  key={s.id}
                  class={`gsd-struct-slice ${s.done ? 'gsd-struct-done' : 'gsd-struct-pending'}`}
                >
                  {s.done ? '✓' : '○'} {s.id} {s.name}
                </div>
              ))}
            </div>
          ))}
        </div>
      )}
    </>
  );
}
