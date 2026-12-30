// Runs where the sound of the microphone arrives, and hands it to lib/mic.js in pieces.
class Take extends AudioWorkletProcessor {
  constructor() { super(); this.piece = []; this.count = 0; }

  process([input]) {
    if (input[0]) {
      this.piece.push(input[0].slice());
      this.count += input[0].length;
      if (this.count >= 1024) {
        const all = new Float32Array(this.count);
        let at = 0;
        for (const p of this.piece) { all.set(p, at); at += p.length; }
        this.port.postMessage(all, [all.buffer]);
        [this.piece, this.count] = [[], 0];
      }
    }
    return true;
  }
}
registerProcessor('take', Take);
