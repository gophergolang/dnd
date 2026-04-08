'use client';

import { useState, useEffect } from 'react';
import { api } from '@/lib/api';

interface CharacterCreatorProps {
  campaignId: number;
  onCreated: (character: any) => void;
}

const ALIGNMENTS = [
  'Lawful Good', 'Neutral Good', 'Chaotic Good',
  'Lawful Neutral', 'True Neutral', 'Chaotic Neutral',
  'Lawful Evil', 'Neutral Evil', 'Chaotic Evil',
];

const BACKGROUNDS = [
  'Acolyte', 'Charlatan', 'Criminal', 'Entertainer', 'Folk Hero',
  'Guild Artisan', 'Hermit', 'Noble', 'Outlander', 'Sage',
  'Sailor', 'Soldier', 'Urchin',
];

export default function CharacterCreator({ campaignId, onCreated }: CharacterCreatorProps) {
  const [step, setStep] = useState(1);
  const [races, setRaces] = useState<Record<string, any>>({});
  const [classes, setClasses] = useState<Record<string, any>>({});
  const [form, setForm] = useState({
    name: '', race: '', class: '', background: '', alignment: '',
    strength: 10, dexterity: 10, constitution: 10, intelligence: 10, wisdom: 10, charisma: 10,
    personality: '', backstory: '',
  });
  const [scores, setScores] = useState<number[]>([]);
  const [creating, setCreating] = useState(false);

  useEffect(() => {
    api.listRaces().then(setRaces);
    api.listClasses().then(setClasses);
  }, []);

  const rollScores = async () => {
    const result = await api.rollAbilityScores();
    setScores(result.scores);
  };

  const useStandardArray = () => {
    setScores([15, 14, 13, 12, 10, 8]);
  };

  const assignScore = (ability: string, value: number) => {
    setForm(f => ({ ...f, [ability]: value }));
  };

  const handleCreate = async () => {
    setCreating(true);
    try {
      const char = await api.createCharacter(campaignId, form);
      onCreated(char);
    } catch (err: any) {
      alert(err.message);
    } finally {
      setCreating(false);
    }
  };

  const raceList = Object.entries(races);
  const classList = Object.entries(classes);

  return (
    <div className="character-creator">
      <h2>Create Your Character</h2>
      <div className="cc-steps">
        {[1, 2, 3, 4].map(s => (
          <div key={s} className={`cc-step ${step === s ? 'active' : step > s ? 'done' : ''}`}>
            {s}
          </div>
        ))}
      </div>

      {step === 1 && (
        <div className="cc-section">
          <h3>Choose Your Race</h3>
          <div className="cc-grid">
            {raceList.map(([key, race]) => (
              <button
                key={key}
                className={`cc-option ${form.race === key ? 'selected' : ''}`}
                onClick={() => setForm(f => ({ ...f, race: key }))}
              >
                <strong>{race.name}</strong>
                <span>Speed: {race.speed}ft</span>
                <span>{race.traits?.join(', ')}</span>
              </button>
            ))}
          </div>
          <h3>Choose Your Class</h3>
          <div className="cc-grid">
            {classList.map(([key, cls]) => (
              <button
                key={key}
                className={`cc-option ${form.class === key ? 'selected' : ''}`}
                onClick={() => setForm(f => ({ ...f, class: key }))}
              >
                <strong>{cls.name}</strong>
                <span>Hit Die: d{cls.hitDie}</span>
                <span>Primary: {cls.primaryAbility}</span>
              </button>
            ))}
          </div>
          <button className="cc-next" disabled={!form.race || !form.class} onClick={() => setStep(2)}>
            Next: Ability Scores
          </button>
        </div>
      )}

      {step === 2 && (
        <div className="cc-section">
          <h3>Ability Scores</h3>
          <div className="cc-score-buttons">
            <button onClick={rollScores}>Roll 4d6 Drop Lowest</button>
            <button onClick={useStandardArray}>Use Standard Array</button>
          </div>
          {scores.length > 0 && (
            <div className="cc-score-pool">
              <p>Assign these scores:</p>
              <div className="cc-scores">{scores.map((s, i) => <span key={i} className="cc-score-badge">{s}</span>)}</div>
            </div>
          )}
          <div className="cc-ability-assign">
            {(['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'] as const).map(ability => (
              <div key={ability} className="cc-ability-row">
                <label>{ability.charAt(0).toUpperCase() + ability.slice(1)}</label>
                <select
                  value={form[ability]}
                  onChange={e => assignScore(ability, parseInt(e.target.value))}
                >
                  <option value={10}>10</option>
                  {scores.map((s, i) => <option key={i} value={s}>{s}</option>)}
                </select>
                <span className="cc-mod">
                  {(() => { const m = Math.floor((form[ability] - 10) / 2); return m >= 0 ? `+${m}` : m; })()}
                </span>
              </div>
            ))}
          </div>
          <div className="cc-nav">
            <button onClick={() => setStep(1)}>Back</button>
            <button className="cc-next" onClick={() => setStep(3)}>Next: Background</button>
          </div>
        </div>
      )}

      {step === 3 && (
        <div className="cc-section">
          <h3>Background & Details</h3>
          <div className="cc-field">
            <label>Character Name</label>
            <input value={form.name} onChange={e => setForm(f => ({ ...f, name: e.target.value }))} placeholder="Enter name..." />
          </div>
          <div className="cc-field">
            <label>Background</label>
            <div className="cc-bg-grid">
              {BACKGROUNDS.map(bg => (
                <button key={bg} className={`cc-bg-option ${form.background === bg.toLowerCase() ? 'selected' : ''}`}
                  onClick={() => setForm(f => ({ ...f, background: bg.toLowerCase() }))}>
                  {bg}
                </button>
              ))}
            </div>
          </div>
          <div className="cc-field">
            <label>Alignment</label>
            <select value={form.alignment} onChange={e => setForm(f => ({ ...f, alignment: e.target.value }))}>
              <option value="">Select alignment...</option>
              {ALIGNMENTS.map(a => <option key={a} value={a.toLowerCase()}>{a}</option>)}
            </select>
          </div>
          <div className="cc-nav">
            <button onClick={() => setStep(2)}>Back</button>
            <button className="cc-next" disabled={!form.name} onClick={() => setStep(4)}>Next: Personality</button>
          </div>
        </div>
      )}

      {step === 4 && (
        <div className="cc-section">
          <h3>Personality & Backstory</h3>
          <div className="cc-field">
            <label>Personality Traits</label>
            <textarea value={form.personality} onChange={e => setForm(f => ({ ...f, personality: e.target.value }))}
              placeholder="Describe your character's personality..." rows={3} />
          </div>
          <div className="cc-field">
            <label>Backstory</label>
            <textarea value={form.backstory} onChange={e => setForm(f => ({ ...f, backstory: e.target.value }))}
              placeholder="What's your character's story?" rows={5} />
          </div>

          <div className="cc-summary">
            <h4>Summary</h4>
            <p><strong>{form.name}</strong> — {form.race} {form.class}</p>
            <p>Background: {form.background} | Alignment: {form.alignment}</p>
            <p>STR {form.strength} DEX {form.dexterity} CON {form.constitution} INT {form.intelligence} WIS {form.wisdom} CHA {form.charisma}</p>
          </div>

          <div className="cc-nav">
            <button onClick={() => setStep(3)}>Back</button>
            <button className="cc-create" disabled={creating} onClick={handleCreate}>
              {creating ? 'Creating...' : 'Create Character'}
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
