'use client';

import { useState, useEffect } from 'react';
import { api } from '@/lib/api';
import type { InventoryItem } from '@/lib/types';

export default function InventoryPanel({ characterId, refreshKey }: { characterId: number; refreshKey?: number }) {
  const [items, setItems] = useState<InventoryItem[]>([]);

  useEffect(() => {
    api.listInventory(characterId).then(setItems);
  }, [characterId, refreshKey]);

  const equipped = items.filter(i => i.isEquipped);
  const backpack = items.filter(i => !i.isEquipped);

  return (
    <div className="inventory-panel">
      <h3>Inventory</h3>

      {equipped.length > 0 && (
        <div className="inv-section">
          <h4>Equipped</h4>
          {equipped.map(item => (
            <div key={item.id} className="inv-item equipped">
              <span className="inv-item-name">{item.name}</span>
              {item.damageDice && <span className="inv-item-detail">{item.damageDice} {item.damageType}</span>}
              {item.acBonus > 0 && <span className="inv-item-detail">AC +{item.acBonus}</span>}
              {item.isMagical && <span className="inv-item-magical">+{item.magicBonus}</span>}
            </div>
          ))}
        </div>
      )}

      <div className="inv-section">
        <h4>Backpack ({backpack.length})</h4>
        {backpack.length === 0 && <p className="inv-empty">Empty</p>}
        {backpack.map(item => (
          <div key={item.id} className="inv-item">
            <span className="inv-item-name">
              {item.name}
              {item.quantity > 1 && ` (x${item.quantity})`}
            </span>
            <span className="inv-item-type">{item.itemType}</span>
          </div>
        ))}
      </div>
    </div>
  );
}
