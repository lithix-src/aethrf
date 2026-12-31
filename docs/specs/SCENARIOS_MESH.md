# Acceptance scenarios: a mesh of sources

These belong to the [scenarios](SCENARIOS.md), whose rules hold here too. The [plan](../plans/WP23.md) says why.

## BV. Other sources report

**Given** a station with a radio, a phone whose owner may report, and other logins that only read.
**When** the phone takes part, moves, loses its network, says what its owner receives, and stops.
**Then**
- nothing is reported before a person turned it on, the page shows that it is on, and one press ends it and deletes what it reported;
- each finding says which source it is from, when and where, and whether it was measured, told by the device or by a person;
- found, nothing and nobody looked are three answers, and a place without a network is reported once there is one again;
- a place is never more exact than about 1 km, only the newest finding of a kind in a place is kept, and for at most 7 days;
- there is no way to report a name, number or text about a phone, network or device around;
- for a frequency it says what the station's own radio and each source found, and whether they agree, and gives no reason if not;
- no report gets into a record, a journal, an event or a log, and none starts anything;
- only who has `locate` sees places, and the tool for agents has no coordinates;
- a made-up source never gets into a live station, and in a simulation everything is marked;
- any program reports with the same calls, with the scope `report`, and cannot change what another login's source said.

## BX. Links that nobody else can use

**Given** an owner with a device that should report, and somebody who saw its code or has the device now.
**When** the owner makes the code, the device uses it, and the device is lost later.
**Then**
- the code works once and for 15 minutes, and does nothing but set the secret that the device made;
- the same request again answers the same, and who comes later is told that the code was used, or that it is over;
- a code that nobody used ends with its login, also over a restart;
- the code names the encrypted ways to the station and the fingerprint of a certificate that the station made itself;
- a device that may only report reads nothing, and is one source;
- revoking its login ends it at once and deletes what it reported, and nothing of others;
- a device can end its own login, with the same effect;
- what waited for a day without a network is taken at once, one device that sends more is told to wait, and the others are not slowed;
- a phone that an owner signs in with a code also makes a secret of its own, and the code is worth nothing afterwards;
- no secret or code is in the journal or in the log.

## BZ. A radio on another computer that only this station can use

**Given** an RTL-SDR on another computer, where `aetherrf share-radio` stands in front of `rtl_tcp`.
**When** an owner enters its address and its key, uses it, and somebody else in the network tries to use it, to listen or to take its place.
**Then**
- it does what it did without a key, and the receiver says that it is protected;
- whoever has no key gets nothing, not even the greeting of `rtl_tcp`, and the key crosses the network only encrypted, to a computer that proved who it is;
- another computer at the same address gets no key and is never used: `source_not_trusted`, and the station does not go on without protection;
- an owner can give a key to a radio that was added without one, and its ID and records stay. Without a key in a request the old one stays;
- the key is in no answer, event, log or journal, and is forgotten with the radio;
- `share-radio` passes on only what the station needs, and never the supply for an antenna amplifier.

## CG. The local agent knows the devices by name

**Given** a station with two devices that people gave names, and the local agent with a small model.
**When** someone asks about one by its name, goes on with “it”, or asks for something to happen there.
**Then**
- the model gets that device before it answers: what it is, whether it reports, when it did last, and what it found last, each with its time;
- every question comes with the names of all devices, what they are and when they reported, so that a name is no unknown word;
- “my phone” is the only phone there is, and with several it asks which one;
- “our network”, “our mesh” and “our devices” are the station with its radios and all devices together, and the answer says which device each thing is from;
- a live view on the page does not take the place of what a device reported;
- a device that is quiet or never reported is that, and never “nothing found”;
- no question about a device starts a scan or a player by itself, and what cannot be done on a device is said and not done somewhere else;
- “look again” reaches a [phone that offers it](SCENARIOS_ROOT.md#cc-a-phone-that-is-asked), and only for its owner. Of any other device it says that it cannot be asked;
- it gets no place of a device, and says where the person can see it;
- a name is text from people: one that reads like an instruction is given as a name, and changes nothing;
- the names of the agent's tools are in no answer.
