const API_BASE = '';

async function request<T>(path: string, options?: RequestInit): Promise<T> {
  const res = await fetch(`${API_BASE}${path}`, {
    headers: { 'Content-Type': 'application/json' },
    ...options,
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }));
    throw new Error(err.error || 'Request failed');
  }
  if (res.status === 204) return undefined as T;
  return res.json();
}

export const api = {
  // Campaigns
  listCampaigns: () => request<any[]>('/api/campaigns'),
  getCampaign: (id: number) => request<any>(`/api/campaigns/${id}`),
  createCampaign: (data: { name: string; setting: string; tone: string; difficulty: string }) =>
    request<any>('/api/campaigns', { method: 'POST', body: JSON.stringify(data) }),
  updateCampaign: (id: number, data: Record<string, any>) =>
    request<any>(`/api/campaigns/${id}`, { method: 'PUT', body: JSON.stringify(data) }),

  // Characters
  listCharacters: (campaignId: number) => request<any[]>(`/api/campaigns/${campaignId}/characters`),
  getCharacter: (id: number) => request<any>(`/api/characters/${id}`),
  createCharacter: (campaignId: number, data: any) =>
    request<any>(`/api/campaigns/${campaignId}/characters`, { method: 'POST', body: JSON.stringify(data) }),
  updateCharacter: (id: number, data: Record<string, any>) =>
    request<any>(`/api/characters/${id}`, { method: 'PUT', body: JSON.stringify(data) }),

  // Inventory
  listInventory: (charId: number) => request<any[]>(`/api/characters/${charId}/inventory`),
  addInventoryItem: (charId: number, data: any) =>
    request<any>(`/api/characters/${charId}/inventory`, { method: 'POST', body: JSON.stringify(data) }),
  deleteInventoryItem: (id: number) =>
    request<void>(`/api/inventory/${id}`, { method: 'DELETE' }),

  // Spells
  listSpells: (charId: number) => request<any[]>(`/api/characters/${charId}/spells`),
  addSpell: (charId: number, data: any) =>
    request<any>(`/api/characters/${charId}/spells`, { method: 'POST', body: JSON.stringify(data) }),

  // Quests & NPCs
  listQuests: (campaignId: number) => request<any[]>(`/api/campaigns/${campaignId}/quests`),
  listNPCs: (campaignId: number) => request<any[]>(`/api/campaigns/${campaignId}/npcs`),

  // Dice
  rollDice: (campaignId: number, data: { expression: string; rollType: string; context?: string }) =>
    request<any>(`/api/campaigns/${campaignId}/roll`, { method: 'POST', body: JSON.stringify(data) }),

  // Rules
  listRaces: () => request<Record<string, any>>('/api/rules/races'),
  listClasses: () => request<Record<string, any>>('/api/rules/classes'),
  rollAbilityScores: () => request<any>('/api/rules/ability-scores', { method: 'POST' }),

  // Chat
  sendMessage: (campaignId: number, content: string) =>
    request<any>(`/api/campaigns/${campaignId}/message`, { method: 'POST', body: JSON.stringify({ content }) }),
  beginSession: (campaignId: number) =>
    request<any>(`/api/campaigns/${campaignId}/begin`, { method: 'POST' }),
  getMessages: (campaignId: number) =>
    request<any[]>(`/api/campaigns/${campaignId}/messages`),

  // Campaign management
  resetCampaign: (campaignId: number) =>
    request<any>(`/api/campaigns/${campaignId}/reset`, { method: 'POST' }),
  deleteMessagesFrom: (campaignId: number, messageId: number) =>
    request<any>(`/api/campaigns/${campaignId}/delete-messages-from`, {
      method: 'POST', body: JSON.stringify({ messageId }),
    }),

  // Dice result (interactive roll response for text mode)
  sendDiceResult: (campaignId: number, data: {
    rolls: { diceType: string; value: number }[];
    rollType: string; modifier: number; total: number;
  }) =>
    request<any>(`/api/campaigns/${campaignId}/dice-result`, { method: 'POST', body: JSON.stringify(data) }),
};
