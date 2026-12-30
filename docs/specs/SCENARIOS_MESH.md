# Acceptance scenarios: a mesh of sources

These belong to the [scenarios](SCENARIOS.md), whose rules hold here too. The [plan](../plans/WP23.md) says why.

## BT. Other sources report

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
