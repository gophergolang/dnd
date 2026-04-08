'use client';

interface Combatant {
  name: string;
  init: number;
  hp: number;
  maxHp: number;
  ac: number;
  type: 'player' | 'enemy' | 'ally';
}

interface CombatTrackerProps {
  round: number;
  currentTurn: number;
  initiative: Combatant[];
}

export default function CombatTracker({ round, currentTurn, initiative }: CombatTrackerProps) {
  if (!initiative || initiative.length === 0) return null;

  return (
    <div className="combat-tracker">
      <div className="combat-header">
        <h3>Combat</h3>
        <span className="combat-round">Round {round}</span>
      </div>
      <div className="combat-initiative">
        {initiative.map((c, i) => (
          <div key={i} className={`combat-entry ${c.type} ${i === currentTurn ? 'active-turn' : ''}`}>
            <div className="combat-init">{c.init}</div>
            <div className="combat-info">
              <div className="combat-name">{c.name}</div>
              <div className="combat-hp-bar">
                <div className="combat-hp-fill" style={{ width: `${(c.hp / c.maxHp) * 100}%` }} />
              </div>
              <div className="combat-stats">HP {c.hp}/{c.maxHp} | AC {c.ac}</div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
