'use client';

import { useState, useRef, useCallback, useEffect } from 'react';

import type { DiceRequest, DiceRollResult } from '@/lib/types';

interface UseVoiceChatOptions {
  campaignId: number;
  onTranscript?: (text: string, role: 'user' | 'assistant') => void;
  onStateUpdate?: (data: any) => void;
  onDiceRequest?: (request: DiceRequest) => void;
  onError?: (message: string) => void;
  onReady?: () => void;
}

interface UseVoiceChatReturn {
  isConnected: boolean;
  isListening: boolean;
  isSpeaking: boolean;
  connect: () => Promise<void>;
  disconnect: () => void;
  toggleMic: () => void;
  setDiceRolling: (rolling: boolean) => void;
  sendTextAction: (text: string) => void;
  sendDiceResponse: (rolls: DiceRollResult[], requestId: string, rollContext: string) => void;
}

const INPUT_SAMPLE_RATE = 16000;
const OUTPUT_SAMPLE_RATE = 24000;
const CHUNK_SAMPLES = INPUT_SAMPLE_RATE * 0.1; // 100ms = 1600 samples

function int16ToFloat32(int16: Int16Array): Float32Array {
  const float32 = new Float32Array(int16.length);
  for (let i = 0; i < int16.length; i++) {
    float32[i] = int16[i] / (int16[i] < 0 ? 0x8000 : 0x7FFF);
  }
  return float32;
}

function float32ToInt16(float32: Float32Array): Int16Array {
  const int16 = new Int16Array(float32.length);
  for (let i = 0; i < float32.length; i++) {
    const s = Math.max(-1, Math.min(1, float32[i]));
    int16[i] = s < 0 ? s * 0x8000 : s * 0x7FFF;
  }
  return int16;
}

function base64Encode(buffer: ArrayBuffer): string {
  const bytes = new Uint8Array(buffer);
  let binary = '';
  for (let i = 0; i < bytes.byteLength; i++) {
    binary += String.fromCharCode(bytes[i]);
  }
  return btoa(binary);
}

function base64Decode(base64: string): ArrayBuffer {
  const binary = atob(base64);
  const bytes = new Uint8Array(binary.length);
  for (let i = 0; i < binary.length; i++) {
    bytes[i] = binary.charCodeAt(i);
  }
  return bytes.buffer;
}

function downsample(buffer: Float32Array, inputRate: number, outputRate: number): Float32Array {
  if (inputRate === outputRate) return buffer;
  const ratio = inputRate / outputRate;
  const newLength = Math.round(buffer.length / ratio);
  const result = new Float32Array(newLength);
  for (let i = 0; i < newLength; i++) {
    const srcIndex = i * ratio;
    const low = Math.floor(srcIndex);
    const high = Math.min(low + 1, buffer.length - 1);
    const frac = srcIndex - low;
    result[i] = buffer[low] * (1 - frac) + buffer[high] * frac;
  }
  return result;
}

export function useVoiceChat(options: UseVoiceChatOptions): UseVoiceChatReturn {
  const { campaignId, onTranscript, onStateUpdate, onDiceRequest, onError, onReady } = options;

  const [isConnected, setIsConnected] = useState(false);
  const [isListening, setIsListening] = useState(false);
  const [isSpeaking, setIsSpeaking] = useState(false);

  const wsRef = useRef<WebSocket | null>(null);
  const audioContextRef = useRef<AudioContext | null>(null);
  const streamRef = useRef<MediaStream | null>(null);
  const processorRef = useRef<AudioWorkletNode | ScriptProcessorNode | null>(null);
  const sourceRef = useRef<MediaStreamAudioSourceNode | null>(null);
  const playbackContextRef = useRef<AudioContext | null>(null);
  const nextPlayTimeRef = useRef(0);
  const micMutedRef = useRef(false);
  const manualMuteRef = useRef(false);
  const diceRollingRef = useRef(false);
  const preBufferRef = useRef<AudioBuffer[]>([]);
  const preBufferingRef = useRef(true);
  const speakingIntervalRef = useRef<ReturnType<typeof setInterval> | null>(null);

  const PRE_BUFFER_COUNT = 3;

  const onTranscriptRef = useRef(onTranscript);
  const onStateUpdateRef = useRef(onStateUpdate);
  const onDiceRequestRef = useRef(onDiceRequest);
  const onErrorRef = useRef(onError);
  const onReadyRef = useRef(onReady);
  useEffect(() => {
    onTranscriptRef.current = onTranscript;
    onStateUpdateRef.current = onStateUpdate;
    onDiceRequestRef.current = onDiceRequest;
    onErrorRef.current = onError;
    onReadyRef.current = onReady;
  });

  const scheduleBuffer = useCallback((audioBuffer: AudioBuffer) => {
    const ctx = playbackContextRef.current;
    if (!ctx) return;
    const source = ctx.createBufferSource();
    source.buffer = audioBuffer;
    source.connect(ctx.destination);
    const now = ctx.currentTime;
    const startTime = Math.max(now + 0.05, nextPlayTimeRef.current);
    source.start(startTime);
    nextPlayTimeRef.current = startTime + audioBuffer.duration;
  }, []);

  const enqueueAudio = useCallback((base64Data: string) => {
    const ctx = playbackContextRef.current;
    if (!ctx) return;
    if (ctx.state === 'suspended') ctx.resume();

    const arrayBuffer = base64Decode(base64Data);
    const int16 = new Int16Array(arrayBuffer);
    const float32 = int16ToFloat32(int16);

    const audioBuffer = ctx.createBuffer(1, float32.length, OUTPUT_SAMPLE_RATE);
    audioBuffer.getChannelData(0).set(float32);

    if (preBufferingRef.current) {
      preBufferRef.current.push(audioBuffer);
      if (preBufferRef.current.length >= PRE_BUFFER_COUNT) {
        for (const buf of preBufferRef.current) scheduleBuffer(buf);
        preBufferRef.current = [];
        preBufferingRef.current = false;
      }
    } else {
      scheduleBuffer(audioBuffer);
    }
  }, [scheduleBuffer]);

  const handleWebSocketMessage = useCallback((event: MessageEvent) => {
    try {
      const msg = JSON.parse(event.data);
      switch (msg.type) {
        case 'ready':
          onReadyRef.current?.();
          break;
        case 'audio':
          enqueueAudio(msg.data);
          break;
        case 'transcript':
          onTranscriptRef.current?.(msg.text, msg.role);
          break;
        case 'state_update':
          onStateUpdateRef.current?.(msg.data);
          break;
        case 'dice_request':
          onDiceRequestRef.current?.(msg.data);
          break;
        case 'dice_result':
          onStateUpdateRef.current?.(msg.data);
          break;
        case 'error':
          onErrorRef.current?.(msg.message);
          break;
      }
    } catch {
      // Ignore non-JSON
    }
  }, [enqueueAudio]);

  const sendAudioChunk = useCallback((int16Buffer: ArrayBuffer, ws: WebSocket) => {
    if (ws.readyState !== WebSocket.OPEN) return;
    ws.send(JSON.stringify({
      type: 'audio',
      data: base64Encode(int16Buffer),
      mimeType: `audio/pcm;rate=${INPUT_SAMPLE_RATE}`,
    }));
  }, []);

  const startMicrophone = useCallback(async (ws: WebSocket) => {
    const stream = await navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true, autoGainControl: true },
    });
    streamRef.current = stream;

    const audioContext = new AudioContext();
    audioContextRef.current = audioContext;
    const source = audioContext.createMediaStreamSource(stream);
    sourceRef.current = source;

    try {
      await audioContext.audioWorklet.addModule('/pcm-processor.js');
      const worklet = new AudioWorkletNode(audioContext, 'pcm-processor');
      processorRef.current = worklet;
      worklet.port.onmessage = (e) => {
        if (micMutedRef.current) return;
        if (e.data.type === 'audio') sendAudioChunk(e.data.samples, ws);
      };
      source.connect(worklet);
      worklet.connect(audioContext.destination);
    } catch {
      const bufferSize = 4096;
      const processor = audioContext.createScriptProcessor(bufferSize, 1, 1);
      processorRef.current = processor;
      let sampleBuffer = new Float32Array(0);
      processor.onaudioprocess = (e) => {
        if (micMutedRef.current) return;
        const input = e.inputBuffer.getChannelData(0);
        const downsampled = audioContext.sampleRate !== INPUT_SAMPLE_RATE
          ? downsample(input, audioContext.sampleRate, INPUT_SAMPLE_RATE)
          : new Float32Array(input);
        const newBuf = new Float32Array(sampleBuffer.length + downsampled.length);
        newBuf.set(sampleBuffer);
        newBuf.set(downsampled, sampleBuffer.length);
        sampleBuffer = newBuf;
        while (sampleBuffer.length >= CHUNK_SAMPLES) {
          const chunk = sampleBuffer.slice(0, CHUNK_SAMPLES);
          sampleBuffer = sampleBuffer.slice(CHUNK_SAMPLES);
          sendAudioChunk(float32ToInt16(chunk).buffer as ArrayBuffer, ws);
        }
      };
      source.connect(processor);
      processor.connect(audioContext.destination);
    }

    setIsListening(true);
  }, [sendAudioChunk]);

  const stopMicrophone = useCallback(() => {
    processorRef.current?.disconnect();
    sourceRef.current?.disconnect();
    audioContextRef.current?.close();
    streamRef.current?.getTracks().forEach(t => t.stop());
    processorRef.current = null;
    sourceRef.current = null;
    audioContextRef.current = null;
    streamRef.current = null;
    setIsListening(false);
  }, []);

  const connect = useCallback(async () => {
    if (wsRef.current) return;

    playbackContextRef.current = new AudioContext({ sampleRate: OUTPUT_SAMPLE_RATE });
    nextPlayTimeRef.current = 0;
    preBufferRef.current = [];
    preBufferingRef.current = true;

    speakingIntervalRef.current = setInterval(() => {
      const ctx = playbackContextRef.current;
      const speaking = !!ctx && nextPlayTimeRef.current > ctx.currentTime;
      setIsSpeaking(prev => prev === speaking ? prev : speaking);
      // Auto-mute mic while AI is speaking or dice are being rolled
      if ((speaking || diceRollingRef.current) && !micMutedRef.current) {
        micMutedRef.current = true;
        setIsListening(false);
      } else if (!speaking && !diceRollingRef.current && micMutedRef.current && !manualMuteRef.current) {
        micMutedRef.current = false;
        setIsListening(true);
      }
    }, 200);

    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    const isDev = process.env.NODE_ENV === 'development';
    const host = isDev ? 'localhost:8090' : window.location.host;
    const url = `${protocol}//${host}/api/campaigns/${campaignId}/voice`;

    const ws = new WebSocket(url);
    wsRef.current = ws;

    ws.onopen = async () => {
      setIsConnected(true);
      try {
        await startMicrophone(ws);
      } catch (err: any) {
        onErrorRef.current?.(err.name === 'NotAllowedError'
          ? 'Microphone access denied. Please allow microphone access.'
          : 'Failed to access microphone: ' + err.message);
        ws.close();
      }
    };

    ws.onmessage = handleWebSocketMessage;
    ws.onerror = () => onErrorRef.current?.('Voice connection error');
    ws.onclose = () => {
      wsRef.current = null;
      setIsConnected(false);
      stopMicrophone();
      if (speakingIntervalRef.current) {
        clearInterval(speakingIntervalRef.current);
        speakingIntervalRef.current = null;
      }
      preBufferRef.current = [];
      preBufferingRef.current = true;
      setIsSpeaking(false);
      playbackContextRef.current?.close();
      playbackContextRef.current = null;
    };
  }, [campaignId, handleWebSocketMessage, startMicrophone, stopMicrophone]);

  const disconnect = useCallback(() => { wsRef.current?.close(); }, []);

  const toggleMic = useCallback(() => {
    manualMuteRef.current = !manualMuteRef.current;
    micMutedRef.current = manualMuteRef.current;
    setIsListening(!micMutedRef.current);
  }, []);

  const setDiceRolling = useCallback((rolling: boolean) => {
    diceRollingRef.current = rolling;
    if (rolling) {
      micMutedRef.current = true;
      setIsListening(false);
    }
    // Unmuting is handled by the auto-mute interval
  }, []);

  const sendTextAction = useCallback((text: string) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({ type: 'text_action', content: text }));
    }
  }, []);

  const sendDiceResponse = useCallback((rolls: DiceRollResult[], requestId: string, rollContext: string) => {
    if (wsRef.current?.readyState === WebSocket.OPEN) {
      wsRef.current.send(JSON.stringify({
        type: 'dice_response',
        rolls,
        requestId,
        rollContext,
      }));
    }
  }, []);

  useEffect(() => {
    return () => {
      wsRef.current?.close();
      stopMicrophone();
      if (speakingIntervalRef.current) clearInterval(speakingIntervalRef.current);
      playbackContextRef.current?.close();
    };
  }, [stopMicrophone]);

  return { isConnected, isListening, isSpeaking, connect, disconnect, toggleMic, setDiceRolling, sendTextAction, sendDiceResponse };
}
