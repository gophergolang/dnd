'use client';

import type { Character } from '@/lib/types';

function mod(score: number): string {
  const m = Math.floor((score - 10) / 2);
  return m >= 0 ? `+${m}` : `${m}`;
}

export default function CharacterSheet({ character }: { character: Character }) {
  const c = character;

  return (
    <div className="character-sheet">
      <div className="cs-header">
        <h2>{c.name}</h2>
        <div className="cs-subtitle">
          Level {c.level} {c.race} {c.class}
          {c.subclass && ` (${c.subclass})`}
        </div>
        {c.background && <div className="cs-background">{c.background}</div>}
        {c.alignment && <div className="cs-alignment">{c.alignment}</div>}
      </div>

      <div className="cs-combat-stats">
        <div className="cs-stat-box">
          <div className="cs-stat-value">{c.armorClass}</div>
          <div className="cs-stat-label">AC</div>
        </div>
        <div className="cs-stat-box cs-hp">
          <div className="cs-stat-value">{c.currentHp}/{c.maxHp}</div>
          <div className="cs-stat-label">HP</div>
          <div className="cs-hp-bar">
            <div className="cs-hp-fill" style={{ width: `${Math.max(0, (c.currentHp / c.maxHp) * 100)}%` }} />
          </div>
        </div>
        <div className="cs-stat-box">
          <div className="cs-stat-value">{c.speed}ft</div>
          <div className="cs-stat-label">Speed</div>
        </div>
      </div>

      <div className="cs-abilities">
        {(['strength', 'dexterity', 'constitution', 'intelligence', 'wisdom', 'charisma'] as const).map(ability => {
          const score = c[ability];
          return (
            <div key={ability} className="cs-ability">
              <div className="cs-ability-name">{ability.slice(0, 3).toUpperCase()}</div>
              <div className="cs-ability-mod">{mod(score)}</div>
              <div className="cs-ability-score">{score}</div>
            </div>
          );
        })}
      </div>

      <div className="cs-details">
        <div className="cs-section">
          <h3>Hit Dice</h3>
          <p>{c.hitDice} ({c.hitDiceRemaining} remaining)</p>
        </div>

        {c.proficiencies && c.proficiencies !== '[]' && (
          <div className="cs-section">
            <h3>Proficiencies</h3>
            <p>{JSON.parse(c.proficiencies).join(', ')}</p>
          </div>
        )}

        {c.languages && c.languages !== '[]' && (
          <div className="cs-section">
            <h3>Languages</h3>
            <p>{JSON.parse(c.languages).join(', ')}</p>
          </div>
        )}

        <div className="cs-section">
          <h3>Currency</h3>
          <div className="cs-currency">
            {c.platinum > 0 && <span>{c.platinum} PP</span>}
            <span>{c.gold} GP</span>
            {c.silver > 0 && <span>{c.silver} SP</span>}
            {c.copper > 0 && <span>{c.copper} CP</span>}
          </div>
        </div>

        {c.personality && (
          <div className="cs-section">
            <h3>Personality</h3>
            <p>{c.personality}</p>
          </div>
        )}

        {c.backstory && (
          <div className="cs-section">
            <h3>Backstory</h3>
            <p>{c.backstory}</p>
          </div>
        )}
      </div>
    </div>
  );
}
