'use client';

import { useSearchParams, useRouter } from 'next/navigation';
import { Suspense } from 'react';
import CharacterCreator from '@/components/CharacterCreator';

function CharacterCreateInner() {
  const searchParams = useSearchParams();
  const router = useRouter();
  const campaignId = parseInt(searchParams.get('campaignId') || '0');

  if (!campaignId) {
    return <p>No campaign specified.</p>;
  }

  return (
    <div className="create-character-page">
      <CharacterCreator
        campaignId={campaignId}
        onCreated={() => router.push(`/campaign/${campaignId}/`)}
      />
    </div>
  );
}

export default function CharacterCreatePage() {
  return (
    <Suspense fallback={<div className="loading">Loading...</div>}>
      <CharacterCreateInner />
    </Suspense>
  );
}
