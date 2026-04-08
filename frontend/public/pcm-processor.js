// AudioWorklet processor for capturing PCM audio and downsampling to 16kHz mono.
// Runs in a separate audio thread — no main-thread jank.

class PCMProcessor extends AudioWorkletProcessor {
  constructor() {
    super();
    this.buffer = new Float32Array(0);
    this.targetRate = 16000;
    this.chunkSamples = this.targetRate * 0.1; // 100ms chunks = 1600 samples
  }

  process(inputs) {
    const input = inputs[0];
    if (!input || !input[0]) return true;

    const samples = input[0]; // mono channel

    // Downsample if needed
    const ratio = sampleRate / this.targetRate;
    let downsampled;
    if (Math.abs(ratio - 1) < 0.01) {
      downsampled = new Float32Array(samples);
    } else {
      const newLength = Math.round(samples.length / ratio);
      downsampled = new Float32Array(newLength);
      for (let i = 0; i < newLength; i++) {
        const srcIndex = i * ratio;
        const low = Math.floor(srcIndex);
        const high = Math.min(low + 1, samples.length - 1);
        const frac = srcIndex - low;
        downsampled[i] = samples[low] * (1 - frac) + samples[high] * frac;
      }
    }

    // Accumulate
    const newBuffer = new Float32Array(this.buffer.length + downsampled.length);
    newBuffer.set(this.buffer);
    newBuffer.set(downsampled, this.buffer.length);
    this.buffer = newBuffer;

    // Send complete chunks
    while (this.buffer.length >= this.chunkSamples) {
      const chunk = this.buffer.slice(0, this.chunkSamples);
      this.buffer = this.buffer.slice(this.chunkSamples);

      // Convert Float32 to Int16
      const int16 = new Int16Array(chunk.length);
      for (let i = 0; i < chunk.length; i++) {
        const s = Math.max(-1, Math.min(1, chunk[i]));
        int16[i] = s < 0 ? s * 0x8000 : s * 0x7FFF;
      }

      this.port.postMessage({ type: 'audio', samples: int16.buffer }, [int16.buffer]);
    }

    return true;
  }
}

registerProcessor('pcm-processor', PCMProcessor);
