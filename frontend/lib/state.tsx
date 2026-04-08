'use client';

import { createContext, useContext, useState, useCallback, ReactNode } from 'react';
import { api } from './api';
import type { Campaign, Character, ChatMessage } from './types';

interface GameState {
  campaign: Campaign | null;
  characters: Character[];
  activeCharacter: Character | null;
  messages: ChatMessage[];
  loading: boolean;
  setCampaign: (c: Campaign | null) => void;
  loadCampaign: (id: number) => Promise<void>;
  loadCharacters: (campaignId: number) => Promise<void>;
  addMessage: (msg: ChatMessage) => void;
  clearMessages: () => void;
}

const GameContext = createContext<GameState | null>(null);

export function GameProvider({ children }: { children: ReactNode }) {
  const [campaign, setCampaign] = useState<Campaign | null>(null);
  const [characters, setCharacters] = useState<Character[]>([]);
  const [messages, setMessages] = useState<ChatMessage[]>([]);
  const [loading, setLoading] = useState(false);

  const activeCharacter = characters.find(c => c.isActive) || characters[0] || null;

  const loadCampaign = useCallback(async (id: number) => {
    setLoading(true);
    try {
      const c = await api.getCampaign(id);
      setCampaign(c);
    } finally {
      setLoading(false);
    }
  }, []);

  const loadCharacters = useCallback(async (campaignId: number) => {
    const chars = await api.listCharacters(campaignId);
    setCharacters(chars);
  }, []);

  const addMessage = useCallback((msg: ChatMessage) => {
    setMessages(prev => [...prev, { ...msg, timestamp: msg.timestamp || new Date() }]);
  }, []);

  const clearMessages = useCallback(() => setMessages([]), []);

  return (
    <GameContext.Provider value={{
      campaign, characters, activeCharacter, messages, loading,
      setCampaign, loadCampaign, loadCharacters, addMessage, clearMessages,
    }}>
      {children}
    </GameContext.Provider>
  );
}

export function useGame() {
  const ctx = useContext(GameContext);
  if (!ctx) throw new Error('useGame must be used within GameProvider');
  return ctx;
}
