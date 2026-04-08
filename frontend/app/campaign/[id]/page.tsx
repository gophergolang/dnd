'use client';

import { useState, useEffect, useCallback, useRef, use } from 'react';
import { useGame } from '@/lib/state';
import { useVoiceChat } from '@/lib/useVoiceChat';
import CharacterSheet from '@/components/CharacterSheet';
import InventoryPanel from '@/components/InventoryPanel';
import QuestLog from '@/components/QuestLog';
import DiceRoller from '@/components/DiceRoller';
import VoiceOrb from '@/components/VoiceOrb';
import DiceOverlay from '@/components/DiceOverlay';
import type { DiceRequest, DiceRollResult } from '@/lib/types';

interface ActionEntry {
  content: string;
  type: 'state' | 'error';
  timestamp: Date;
}

export default function CampaignPage({ params }: { params: Promise<{ id: string }> }) {
  const { id } = use(params);
  const campaignId = parseInt(id);
  const { campaign, loadCampaign, characters, loadCharacters, activeCharacter } = useGame();
  const [actionFeed, setActionFeed] = useState<ActionEntry[]>([]);
  const [refreshKey, setRefreshKey] = useState(0);
  const [diceRequest, setDiceRequest] = useState<DiceRequest | null>(null);
  const [showResetConfirm, setShowResetConfirm] = useState(false);
  const [resetting, setResetting] = useState(false);
  const [textInput, setTextInput] = useState('');
  const voiceConnectedRef = useRef(false);
  const actionFeedRef = useRef<HTMLDivElement>(null);

  useEffect(() => {
    loadCampaign(campaignId);
    loadCharacters(campaignId);
  }, [campaignId, loadCampaign, loadCharacters]);

  const addAction = useCallback((content: string, type: 'state' | 'error' = 'state') => {
    setActionFeed(prev => [...prev.slice(-49), { content, type, timestamp: new Date() }]);
  }, []);

  const addStateMessages = useCallback((data: any) => {
    if (!data || typeof data !== 'object') return;
    const msgs: string[] = [];

    if (data.hpChange) {
      const delta = Number(data.hpChange);
      if (delta < 0) msgs.push(`You took ${Math.abs(delta)} damage`);
      else if (delta > 0) msgs.push(`You recovered ${delta} HP`);
    }
    if (data.goldChange) {
      const delta = Number(data.goldChange);
      if (delta > 0) msgs.push(`Gained ${delta} gold`);
      else if (delta < 0) msgs.push(`Lost ${Math.abs(delta)} gold`);
    }
    if (data.xpGained) {
      msgs.push(`Earned ${data.xpGained} XP`);
    }
    if (data.itemsGained && Array.isArray(data.itemsGained)) {
      for (const item of data.itemsGained) {
        msgs.push(`Acquired: ${item.name || item}`);
      }
    }
    if (data.itemsLost && Array.isArray(data.itemsLost)) {
      for (const item of data.itemsLost) {
        msgs.push(`Lost: ${typeof item === 'string' ? item : item.name}`);
      }
    }
    if (data.questUpdates && Array.isArray(data.questUpdates)) {
      for (const q of data.questUpdates) {
        if (q.status === 'completed') msgs.push(`Quest completed: ${q.title}`);
        else if (q.status === 'failed') msgs.push(`Quest failed: ${q.title}`);
        else msgs.push(`New quest: ${q.title}`);
      }
    }
    if (data.npcsEncountered && Array.isArray(data.npcsEncountered)) {
      for (const npc of data.npcsEncountered) {
        msgs.push(`Met: ${npc.name}${npc.role ? ` (${npc.role})` : ''}`);
      }
    }
    if (data.locationChange && data.locationChange.name) {
      msgs.push(`Moved to: ${data.locationChange.name}`);
    }
    if (data.conditionsAdded && Array.isArray(data.conditionsAdded)) {
      for (const c of data.conditionsAdded) msgs.push(`Condition: ${c}`);
    }
    if (data.conditionsRemoved && Array.isArray(data.conditionsRemoved)) {
      for (const c of data.conditionsRemoved) msgs.push(`Cured: ${c}`);
    }
    if (data.combatStarted) msgs.push(`Combat started!`);
    if (data.combatEnded) msgs.push(`Combat ended`);

    if (msgs.length > 0) {
      addAction(msgs.join(' \u2022 '));
    }
  }, [addAction]);

  const voiceChat = useVoiceChat({
    campaignId,
    onStateUpdate: (data) => {
      loadCharacters(campaignId);
      setRefreshKey(k => k + 1);
      addStateMessages(data);
    },
    onDiceRequest: (req) => setDiceRequest(req),
    onError: (msg) => addAction(msg, 'error'),
    onReady: () => addAction('Voice connected \u2014 DM is preparing...'),
  });

  useEffect(() => { voiceConnectedRef.current = voiceChat.isConnected; }, [voiceChat.isConnected]);

  useEffect(() => {
    voiceChat.setDiceRolling(!!diceRequest);
  }, [diceRequest, voiceChat.setDiceRolling]);

  // Auto-scroll action feed to top (newest first)
  useEffect(() => {
    actionFeedRef.current?.scrollTo({ top: 0, behavior: 'smooth' });
  }, [actionFeed]);

  const handleDiceComplete = useCallback((rollResults: DiceRollResult[], total: number) => {
    if (!diceRequest) return;

    const keptRolls = rollResults.map(r => r.value);
    const rollStr = keptRolls.length === 1
      ? `d${rollResults[0].diceType.replace('d', '')}(${keptRolls[0]})`
      : rollResults.map(r => r.value).join('+');
    const modStr = diceRequest.modifier !== 0
      ? ` ${diceRequest.modifier >= 0 ? '+' : ''}${diceRequest.modifier}`
      : '';
    addAction(`${diceRequest.rollType}: ${rollStr}${modStr} = ${total}`);

    if (voiceConnectedRef.current) {
      voiceChat.sendDiceResponse(rollResults, diceRequest.requestId, diceRequest.rollType);
    }

    setDiceRequest(null);
  }, [diceRequest, voiceChat, addAction]);

  const handleTextSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!textInput.trim() || !voiceChat.isConnected) return;
    voiceChat.sendTextAction(textInput.trim());
    setTextInput('');
  };

  const handleResetCampaign = async () => {
    setResetting(true);
    try {
      if (voiceChat.isConnected) voiceChat.disconnect();
      const { api } = await import('@/lib/api');
      await api.resetCampaign(campaignId);
      setActionFeed([]);
      setShowResetConfirm(false);
      setRefreshKey(0);
      loadCampaign(campaignId);
      loadCharacters(campaignId);
    } catch (err: any) {
      addAction('Reset failed: ' + err.message, 'error');
    } finally {
      setResetting(false);
    }
  };

  if (!campaign) {
    return <div className="loading">Loading campaign...</div>;
  }

  return (
    <div className="game-page">
      <header className="game-header">
        <a href="/" className="game-back">&larr;</a>
        <div className="game-header-info">
          <h1>{campaign.name}</h1>
          <span className="game-header-meta">
            {campaign.setting && `${campaign.setting} | `}
            {campaign.tone} | {campaign.difficulty}
            {campaign.currentLocation && ` | ${campaign.currentLocation}`}
          </span>
        </div>
      </header>

      <div className="dashboard">
        <div className="dashboard-voice">
          <VoiceOrb
            isConnected={voiceChat.isConnected}
            isListening={voiceChat.isListening}
            isSpeaking={voiceChat.isSpeaking}
            onConnect={voiceChat.connect}
            onDisconnect={voiceChat.disconnect}
            onToggleMic={voiceChat.toggleMic}
          />
        </div>

        <form className="dashboard-text-input" onSubmit={handleTextSubmit}>
          <input
            type="text"
            value={textInput}
            onChange={e => setTextInput(e.target.value)}
            placeholder={voiceChat.isConnected ? 'Type a command...' : 'Connect voice to play'}
            disabled={!voiceChat.isConnected}
            className="chat-input"
          />
          <button type="submit" disabled={!textInput.trim() || !voiceChat.isConnected} className="chat-send-btn">
            Send
          </button>
        </form>

        <div className="dashboard-row">
          <div className="dashboard-section dashboard-col-60">
            <h3>Activity</h3>
            <div className="dashboard-actions" ref={actionFeedRef}>
              {actionFeed.length === 0 && (
                <div className="action-empty">No activity yet — connect voice to begin</div>
              )}
              {[...actionFeed].reverse().map((entry, i) => (
                <div key={i} className={entry.type === 'error' ? 'action-error' : 'action-entry'}>
                  {entry.type === 'state' ? (
                    entry.content.split(' \u2022 ').map((part, j) => (
                      <span key={j} className="action-tag">{part}</span>
                    ))
                  ) : entry.content}
                </div>
              ))}
            </div>
          </div>

          {activeCharacter && (
            <div className="dashboard-section dashboard-col-40">
              <CharacterSheet character={activeCharacter} />
            </div>
          )}
        </div>

        {activeCharacter && (
          <div className="dashboard-section">
            <InventoryPanel characterId={activeCharacter.id} refreshKey={refreshKey} />
          </div>
        )}

        <div className="dashboard-section">
          <QuestLog campaignId={campaignId} refreshKey={refreshKey} />
        </div>

        <div className="dashboard-section">
          <h3>Dice</h3>
          <DiceRoller campaignId={campaignId} />
        </div>

        <div className="dashboard-footer">
          <button className="reset-campaign-btn" onClick={() => setShowResetConfirm(true)}>
            Reset Campaign
          </button>
        </div>
      </div>

      {diceRequest && (
        <DiceOverlay
          dice={diceRequest.dice}
          rollLabel={diceRequest.rollType}
          modifier={diceRequest.modifier}
          onComplete={handleDiceComplete}
          visible={true}
        />
      )}

      {showResetConfirm && (
        <div className="confirm-overlay" onClick={() => setShowResetConfirm(false)}>
          <div className="confirm-dialog" onClick={e => e.stopPropagation()}>
            <h3>Reset Campaign?</h3>
            <p>This will clear all messages, quests, NPCs, locations, and game history. Your character will be kept.</p>
            <p>This cannot be undone.</p>
            <div className="confirm-actions">
              <button className="confirm-cancel" onClick={() => setShowResetConfirm(false)} disabled={resetting}>
                Cancel
              </button>
              <button className="confirm-danger" onClick={handleResetCampaign} disabled={resetting}>
                {resetting ? 'Resetting...' : 'Reset Campaign'}
              </button>
            </div>
          </div>
        </div>
      )}
    </div>
  );
}
