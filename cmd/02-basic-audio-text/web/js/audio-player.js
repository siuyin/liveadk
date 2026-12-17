// audio-player.js: Audio Worklet for PCM playback at 24kHz.

export async function startAudioPlayerWorklet() {
  // 1. Create an AudioContext
  const audioContext = new AudioContext({ sampleRate: 24000 });

  // 2. Load the custom processor code
  const workletURL = new URL('./pcm-player-processor.js', import.meta.url);
  await audioContext.audioWorklet.addModule(workletURL);

  // 3. Create an AudioWorkletNode
  const audioPlayerNode = new AudioWorkletNode(audioContext, 'pcm-player-processor');

  // 4. Connect to the destination
  audioPlayerNode.connect(audioContext.destination);

  return [audioPlayerNode, audioContext];
}
