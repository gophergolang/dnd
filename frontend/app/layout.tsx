import type { Metadata } from 'next';
import { GameProvider } from '@/lib/state';
import './style.css';

export const metadata: Metadata = {
  title: 'D&D Voice DM',
  description: 'An AI-powered Dungeon Master with real-time voice',
};

export const viewport = {
  width: 'device-width',
  initialScale: 1,
  maximumScale: 1,
  viewportFit: 'cover' as const,
};

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="en">
      <body>
        <GameProvider>
          {children}
        </GameProvider>
      </body>
    </html>
  );
}
