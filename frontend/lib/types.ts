export interface Campaign {
  id: number;
  name: string;
  setting: string;
  tone: string;
  difficulty: string;
  worldLore: string;
  currentLocation: string;
  currentScene: string;
  sessionCount: number;
  status: string;
  createdAt: string;
  updatedAt: string;
}

export interface Character {
  id: number;
  campaignId: number;
  name: string;
  race: string;
  class: string;
  subclass: string;
  level: number;
  experience: number;
  background: string;
  alignment: string;
  strength: number;
  dexterity: number;
  constitution: number;
  intelligence: number;
  wisdom: number;
  charisma: number;
  maxHp: number;
  currentHp: number;
  tempHp: number;
  armorClass: number;
  speed: number;
  initiativeBonus: number;
  hitDice: string;
  hitDiceRemaining: number;
  deathSaveSuccess: number;
  deathSaveFailure: number;
  spellSlotsMax: string;
  spellSlotsCurrent: string;
  copper: number;
  silver: number;
  gold: number;
  platinum: number;
  proficiencies: string;
  savingThrows: string;
  languages: string;
  personality: string;
  ideals: string;
  bonds: string;
  flaws: string;
  backstory: string;
  appearance: string;
  conditions: string;
  isActive: boolean;
  createdAt: string;
  updatedAt: string;
}

export interface InventoryItem {
  id: number;
  characterId: number;
  name: string;
  itemType: string;
  description: string;
  quantity: number;
  weight: number;
  isEquipped: boolean;
  equipSlot: string;
  damageDice: string;
  damageType: string;
  weaponProperties: string;
  weaponRange: string;
  acBonus: number;
  isMagical: boolean;
  magicBonus: number;
  specialProperties: string;
  valueCopper: number;
}

export interface Spell {
  id: number;
  characterId: number;
  name: string;
  spellLevel: number;
  school: string;
  castingTime: string;
  spellRange: string;
  components: string;
  duration: string;
  description: string;
  damageDice: string;
  isPrepared: boolean;
  isRitual: boolean;
}

export interface Quest {
  id: number;
  campaignId: number;
  title: string;
  description: string;
  questGiver: string;
  status: string;
  objectives: string;
  rewards: string;
  notes: string;
}

export interface NPC {
  id: number;
  campaignId: number;
  name: string;
  race: string;
  role: string;
  location: string;
  personality: string;
  voiceDescription: string;
  disposition: string;
  lastInteraction: string;
}

export interface DiceResult {
  expression: string;
  rolls: number[];
  modifier: number;
  total: number;
}

export interface DiceRequest {
  rollType: string;       // "Stealth check", "Attack with longsword"
  dice: string;           // "1d20", "2d20kh1", "8d6"
  modifier: number;       // ability mod + proficiency
  ability: string;
  dc?: number;
  requestId: string;
}

export interface DiceRollResult {
  diceType: string;       // "d20", "d6"
  value: number;
}

export interface ChatMessage {
  id?: number;
  role: 'user' | 'assistant' | 'system';
  content: string;
  timestamp?: Date;
  msgType?: 'normal' | 'state' | 'error';
}

export interface RaceInfo {
  name: string;
  abilityBonuses: Record<string, number>;
  speed: number;
  languages: string[];
  traits: string[];
}

export interface ClassInfo {
  name: string;
  hitDie: number;
  primaryAbility: string;
  savingThrows: string[];
  skillChoices: string[];
  numSkills: number;
  startingHp: number;
}
