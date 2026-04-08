'use client';

import { useState, useEffect } from 'react';
import { useRouter } from 'next/navigation';
import { api } from '@/lib/api';
import type { Campaign } from '@/lib/types';

export default function HomePage() {
  const [campaigns, setCampaigns] = useState<Campaign[]>([]);
  const [showCreate, setShowCreate] = useState(false);
  const [form, setForm] = useState({ name: '', setting: '', tone: 'classic', difficulty: 'normal' });
  const [creating, setCreating] = useState(false);
  const router = useRouter();

  useEffect(() => {
    api.listCampaigns().then(setCampaigns).catch(() => {});
  }, []);

  const handleCreate = async () => {
    if (!form.name.trim()) return;
    setCreating(true);
    try {
      const campaign = await api.createCampaign(form);
      router.push(`/create/character/?campaignId=${campaign.id}`);
    } catch (err: any) {
      alert(err.message);
    } finally {
      setCreating(false);
    }
  };

  return (
    <div className="home-page">
      <header className="home-header">
        <h1>D&D Voice DM</h1>
        <p className="home-subtitle">AI-powered Dungeon Master with real-time voice</p>
      </header>

      <main className="home-main">
        {!showCreate ? (
          <>
            <button className="home-new-btn" onClick={() => setShowCreate(true)}>
              + New Campaign
            </button>

            {campaigns.length > 0 && (
              <div className="campaign-list">
                <h2>Your Campaigns</h2>
                {campaigns.map(c => (
                  <div key={c.id} className="campaign-card" onClick={() => router.push(`/campaign/${c.id}/`)}>
                    <div className="campaign-card-name">{c.name}</div>
                    <div className="campaign-card-meta">
                      {c.setting && <span>{c.setting}</span>}
                      <span>{c.tone}</span>
                      <span>{c.difficulty}</span>
                      <span>{c.sessionCount} sessions</span>
                    </div>
                    {c.currentLocation && (
                      <div className="campaign-card-location">Location: {c.currentLocation}</div>
                    )}
                  </div>
                ))}
              </div>
            )}

            {campaigns.length === 0 && (
              <div className="home-empty">
                <p>No campaigns yet. Create one to begin your adventure!</p>
              </div>
            )}
          </>
        ) : (
          <div className="create-campaign">
            <h2>New Campaign</h2>
            <div className="cc-field">
              <label>Campaign Name</label>
              <input value={form.name} onChange={e => setForm(f => ({ ...f, name: e.target.value }))}
                placeholder="The Lost Mines of Phandelver..." autoFocus />
            </div>
            <div className="cc-field">
              <label>Setting</label>
              <input value={form.setting} onChange={e => setForm(f => ({ ...f, setting: e.target.value }))}
                placeholder="Forgotten Realms, Homebrew, Eberron..." />
            </div>
            <div className="cc-field">
              <label>Tone</label>
              <div className="cc-options-row">
                {['classic', 'dark', 'humorous', 'epic'].map(t => (
                  <button key={t} className={`cc-tone-btn ${form.tone === t ? 'selected' : ''}`}
                    onClick={() => setForm(f => ({ ...f, tone: t }))}>
                    {t.charAt(0).toUpperCase() + t.slice(1)}
                  </button>
                ))}
              </div>
            </div>
            <div className="cc-field">
              <label>Difficulty</label>
              <div className="cc-options-row">
                {['easy', 'normal', 'hard', 'deadly'].map(d => (
                  <button key={d} className={`cc-diff-btn ${form.difficulty === d ? 'selected' : ''}`}
                    onClick={() => setForm(f => ({ ...f, difficulty: d }))}>
                    {d.charAt(0).toUpperCase() + d.slice(1)}
                  </button>
                ))}
              </div>
            </div>
            <div className="cc-nav">
              <button onClick={() => setShowCreate(false)}>Cancel</button>
              <button className="cc-create" disabled={!form.name.trim() || creating} onClick={handleCreate}>
                {creating ? 'Creating...' : 'Create & Add Character'}
              </button>
            </div>
          </div>
        )}
      </main>
    </div>
  );
}
