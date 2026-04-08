'use client';

import { useState } from 'react';
import { api } from '@/lib/api';
import type { DiceResult } from '@/lib/types';

export default function DiceRoller({ campaignId }: { campaignId: number }) {
  const [result, setResult] = useState<DiceResult | null>(null);
  const [rolling, setRolling] = useState(false);

  const quickRoll = async (expression: string, rollType: string) => {
    setRolling(true);
    try {
      const res = await api.rollDice(campaignId, { expression, rollType });
      setResult(res.result);
    } finally {
      setTimeout(() => setRolling(false), 300);
    }
  };

  return (
    <div className="dice-roller">
      <div className="dice-quick-buttons">
        <button onClick={() => quickRoll('1d20', 'check')}>d20</button>
        <button onClick={() => quickRoll('1d12', 'damage')}>d12</button>
        <button onClick={() => quickRoll('1d10', 'damage')}>d10</button>
        <button onClick={() => quickRoll('1d8', 'damage')}>d8</button>
        <button onClick={() => quickRoll('1d6', 'damage')}>d6</button>
        <button onClick={() => quickRoll('1d4', 'damage')}>d4</button>
        <button onClick={() => quickRoll('2d6', 'damage')}>2d6</button>
        <button onClick={() => quickRoll('1d100', 'percentile')}>d100</button>
      </div>

      {result && (
        <div className={`dice-result ${rolling ? 'rolling' : ''}`}>
          <div className="dice-total">{result.total}</div>
          <div className="dice-breakdown">
            {result.expression}: [{result.rolls.join(', ')}]
            {result.modifier !== 0 && ` ${result.modifier > 0 ? '+' : ''}${result.modifier}`}
          </div>
        </div>
      )}
    </div>
  );
}
