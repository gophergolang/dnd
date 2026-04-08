'use client';

import { useState, useEffect } from 'react';
import { api } from '@/lib/api';
import type { Quest } from '@/lib/types';

export default function QuestLog({ campaignId, refreshKey }: { campaignId: number; refreshKey?: number }) {
  const [quests, setQuests] = useState<Quest[]>([]);

  useEffect(() => {
    api.listQuests(campaignId).then(setQuests);
  }, [campaignId, refreshKey]);

  return (
    <div className="quest-log">
      <h3>Quest Log</h3>
      {quests.length === 0 && (
        <p className="quest-empty">No active quests. Your adventure is just beginning.</p>
      )}
      {quests.map(q => {
        let objectives: { text: string; done: boolean }[] = [];
        try { objectives = JSON.parse(q.objectives); } catch {}
        return (
          <div key={q.id} className="quest-item">
            <div className="quest-title">{q.title}</div>
            <div className="quest-desc">{q.description}</div>
            {q.questGiver && <div className="quest-giver">From: {q.questGiver}</div>}
            {objectives.length > 0 && (
              <ul className="quest-objectives">
                {objectives.map((obj, i) => (
                  <li key={i} className={obj.done ? 'done' : ''}>{obj.text}</li>
                ))}
              </ul>
            )}
          </div>
        );
      })}
    </div>
  );
}
