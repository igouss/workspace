import { useState } from 'preact/hooks';
import type { Label } from '../types';
import { createLabel, labelTextColor } from '../api';
import { labels, loadLabels, activeProject } from '../state';

interface Props {
  selectedLabelIds: number[];
  onLabelsChange: (ids: number[]) => void;
}

export function LabelManager({ selectedLabelIds, onLabelsChange }: Props) {
  const [newLabelName, setNewLabelName] = useState('');
  const [newLabelColor, setNewLabelColor] = useState('#3b82f6');
  const [errorMsg, setErrorMsg] = useState('');

  function handleCheckbox(labelId: number, checked: boolean) {
    if (checked) {
      onLabelsChange([...selectedLabelIds, labelId]);
    } else {
      onLabelsChange(selectedLabelIds.filter(id => id !== labelId));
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
      // createLabel uses req() which throws on non-ok. Check 409.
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
    <div class="label-manager">
      <div id="label-chips">
        {allLabels.map(l => (
          <label key={l.id} class="label-chip-check" style={{ background: l.color, color: labelTextColor(l.color) }}>
            <input
              type="checkbox"
              value={String(l.id)}
              checked={selectedLabelIds.includes(l.id)}
              onChange={(e) => handleCheckbox(l.id, (e.target as HTMLInputElement).checked)}
            />
            {l.name}
          </label>
        ))}
      </div>
      <form id="new-label-form" onSubmit={handleAddLabel}>
        <input
          id="new-label-name"
          type="text"
          placeholder="New label name"
          value={newLabelName}
          onInput={(e) => setNewLabelName((e.target as HTMLInputElement).value)}
        />
        <input
          type="color"
          value={newLabelColor}
          onInput={(e) => setNewLabelColor((e.target as HTMLInputElement).value)}
        />
        <button type="submit">Add Label</button>
      </form>
      {errorMsg && <span id="label-error">{errorMsg}</span>}
    </div>
  );
}
