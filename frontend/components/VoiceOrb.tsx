'use client';

interface VoiceOrbProps {
  isConnected: boolean;
  isListening: boolean;
  isSpeaking: boolean;
  onConnect: () => void;
  onDisconnect: () => void;
  onToggleMic: () => void;
}

export default function VoiceOrb({ isConnected, isListening, isSpeaking, onConnect, onDisconnect, onToggleMic }: VoiceOrbProps) {
  const orbState = isSpeaking ? 'speaking' : isListening ? 'listening' : isConnected ? 'connected' : 'idle';

  return (
    <div className="voice-orb-container">
      <button
        className={`voice-orb voice-orb-${orbState}`}
        onClick={isConnected ? onDisconnect : onConnect}
        title={isConnected ? 'Disconnect voice' : 'Start voice mode'}
      >
        <div className="voice-orb-inner">
          {!isConnected ? (
            <svg width="32" height="32" viewBox="0 0 24 24" fill="currentColor">
              <path d="M12 14c1.66 0 3-1.34 3-3V5c0-1.66-1.34-3-3-3S9 3.34 9 5v6c0 1.66 1.34 3 3 3z"/>
              <path d="M17 11c0 2.76-2.24 5-5 5s-5-2.24-5-5H5c0 3.53 2.61 6.43 6 6.92V21h2v-3.08c3.39-.49 6-3.39 6-6.92h-2z"/>
            </svg>
          ) : (
            <div className="voice-orb-waves">
              <span></span><span></span><span></span>
            </div>
          )}
        </div>
      </button>

      {isConnected && (
        <button
          className={`voice-mute-btn ${!isListening ? 'muted' : ''}`}
          onClick={onToggleMic}
          title={isListening ? 'Mute mic' : 'Unmute mic'}
        >
          {isListening ? 'Mute' : 'Unmute'}
        </button>
      )}

      <div className="voice-orb-label">
        {!isConnected ? 'Start Voice' : isSpeaking ? 'DM Speaking' : isListening ? 'Listening' : 'Muted'}
      </div>
    </div>
  );
}
