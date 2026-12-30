// Finds out when someone begins and ends to speak, in the sound of a microphone that stays open. It
// compares the sound with the noise of the room, which it learns, and knows nothing of words.
const BEGINS = 0.06; // Seconds that are loud enough, one after the other. A click is shorter.
const ENDS = 0.9; // Seconds of quiet.
const BEFORE = 0.4; // Kept from before it was loud enough, because words begin quietly.
const SHORTEST = 0.25;
const QUIETEST = 0.004; // Below this nothing is a voice, however quiet the room.

// How many times louder than the room a voice has to be.
export const senses = { low: 8, normal: 4, high: 2.5 };

export function makeEar({ sense = 'normal', most = 30 } = {}) {
  let room = 0; // How loud it is while nobody speaks.
  let kept = [];
  let keptFor = 0;
  let loudFor = 0;
  let quietFor = 0;
  let talks = false;
  let tooLong = false; // A television, for example. Nothing of it is taken, until it is quiet.
  let talkedFor = 0;

  const forget = () => { [kept, keptFor, loudFor, quietFor, talks, talkedFor, tooLong] = [[], 0, 0, 0, false, 0, false]; };
  return {
    most,
    talks: () => talks && !tooLong,
    deaf: forget, // For as long as someone calls it.
    // take gets a piece of sound and returns the pieces of what was said, once it is over.
    take(piece, loud, rate) {
      const time = piece.length / rate;
      room ||= loud;
      // The room is learned quickly downwards, and slowly upwards. Speech is no room, unless it never ends.
      if (loud < room || !talks || tooLong) room += (loud - room) * Math.min(1, time * (loud < room ? 6 : 0.08));
      const voice = loud > Math.max(QUIETEST, room * senses[sense] * (talks ? 0.6 : 1));
      kept.push(piece);
      keptFor += time;
      if (!talks) {
        loudFor = voice ? loudFor + time : 0;
        while (keptFor > BEFORE + loudFor && kept.length > 1) keptFor -= kept.shift().length / rate;
        if (loudFor >= BEGINS) [talks, quietFor, talkedFor] = [true, 0, 0];
        return null;
      }
      talkedFor += time;
      quietFor = voice ? 0 : quietFor + time;
      if (keptFor > most) { tooLong = true; kept = []; keptFor = 0; }
      if (quietFor < ENDS) return null;
      const said = !tooLong && talkedFor - quietFor >= SHORTEST ? kept : null;
      forget();
      return said;
    },
  };
}
