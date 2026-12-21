// The graph downmixes to mono at the context's 48 kHz rate. No monitor output.
class VoiceNoteProcessor extends AudioWorkletProcessor {
  process(inputs) {
    const input = inputs[0][0];
    if (input) {
      const samples = Int16Array.from(input, sample => Math.max(-32768, Math.min(32767, Math.round(sample * 32768))));
      this.port.postMessage(samples, [samples.buffer]);
    }
    return true;
  }
}
registerProcessor('voice-note', VoiceNoteProcessor);
