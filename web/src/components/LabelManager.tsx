import { useState } from 'preact/hooks';
import type { Label } from '../types';
import { createLabel, labelTextColor } from '../api';
import { labels, loadLabels, activeProject } from '../state';
import './LabelManager.css';

interface Props {
  selectedLabelIds: number[];
  onLabelsChange: (ids: number[]) => void;
}

export function LabelManager({ selectedLabelIds, onLabelsChange }: Props) {
  const [newLabelName, setNewLabelName] = useState('');
  const [newLabelColor, setNewLabelColor] = useState('#3b82f6');
  const [errorMsg, setErrorMsg] = useState('');

  function handleToggle(labelId: number) {
    if (selectedLabelIds.includes(labelId)) {
      onLabelsChange(selectedLabelIds.filter(id => id !== labelId));
    } else {
      onLabelsChange([...selectedLabelIds, labelId]);
    }
  }

  async function handleAddLabel(e: Event) {
    e.preventDefault();
    const project = activeProject.value;
    if (!project || !newLabelName.trim()) return;

    try {
      await createLabel(project, newLabelName.trim(), newLabelColor);
      await loadLabels();
      setNewLabelName('');
    } catch (err: unknown) {
      const msg = err instanceof Error ? err.message : String(err);
      if (msg.startsWith('409')) {
        setErrorMsg('Label name already exists');
        setTimeout(() => setErrorMsg(''), 3000);
      } else {
        setErrorMsg('Failed to create label');
        setTimeout(() => setErrorMsg(''), 3000);
      }
    }
  }

  const allLabels: Label[] = labels.value;

  return (
    <div id="ticket-labels">
      <div class="ticket-section-label">Labels</div>

      {/* #label-chips id kept for E2E */}
      <div id="label-chips">
        {allLabels.length === 0
          ? <span class="ticket-empty-hint">No labels yet</span>
          : allLabels.map(l => {
            const selected = selectedLabelIds.includes(l.id);
            return (
              <button
                key={l.id}
                type="button"
                class={`label-chip${selected ? ' label-chip--selected' : ''}`}
                style={{ background: l.color, color: labelTextColor(l.color) }}
                onClick={() => handleToggle(l.id)}
                aria-pressed={selected}
              >
                {selected && <span class="label-chip-check">✓</span>}
                {l.name}
                {/* Hidden checkbox kept for E2E: `#label-chips input[value="${labelId}"]` */}
                <input
                  type="checkbox"
                  value={String(l.id)}
                  checked={selected}
                  onChange={() => handleToggle(l.id)}
                  style={{ position: 'absolute', opacity: 0, pointerEvents: 'none', width: 0, height: 0 }}
                />
              </button>
            );
          })
        }
      </div>

      {/* #new-label-form id kept for E2E */}
      <form id="new-label-form" onSubmit={handleAddLabel}>
        {/* #new-label-name id kept for E2E */}
        <input
          id="new-label-name"
          type="text"
          placeholder="New label name"
          value={newLabelName}
          onInput={(e) => setNewLabelName((e.target as HTMLInputElement).value)}
        />
        <div id="label-color-swatch" style={{ background: newLabelColor }}>
          <input
            id="label-color-input"
            type="color"
            value={newLabelColor}
            onInput={(e) => setNewLabelColor((e.target as HTMLInputElement).value)}
            title="Pick label color"
          />
        </div>
        <button type="submit">Add Label</button>
      </form>
      {errorMsg && <span id="label-error">{errorMsg}</span>}
    </div>
  );
}
