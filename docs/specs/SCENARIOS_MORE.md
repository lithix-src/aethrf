# Acceptance scenarios, continued

The second part of the [scenarios](SCENARIOS.md), with the same rules. The table there says what is proven. Back to the
[README](../../README.md).

## AD. Reading the log

**Given** a person, an agent or the owner's model that wants to know why something failed.
**When** the receiver, a scan, a login, the journal, the model or the station itself fails, and they read the log.
**Then**
- every entry has the same form and a code with its meaning, and each kind of problem is there once, with what to do;
- it says when a problem was over, for each radio by itself, and what the log cannot know: the time before it, and what the caller may not see;
- no secret, code, serial number or place is in it, in no answer, on no disk and on no screen;
- without `audit` nobody learns of the logins and jobs of others from it;
- it survives restarts, power cuts and crashes, and a crash is named at the next start;
- a log that cannot be written stops nothing, and a flood of one entry pushes out no other;
- reading it never uses the receiver and never writes to the journal, and an answer is short enough for a small model.

## AE. A look that comes judged

**Given** a scan or live look of anything from one band to the whole spectrum, and a small model that has to explain it.
**When** it reads the snapshot.
**Then**
- the station has measured, judged and ranked the signals, and says for each what speaks for it and against it;
- an empty result names its range, and never becomes “no signals”;
- lines of the receiver are counted and left out, and false signals are doubted with the reason;
- a single scan never says that something comes and goes, and earlier scans made alike are counted;
- a general look leads to at most five places, unnamed signals first, and hides nothing that was found;
- each kind of signal has what to check first, what it is confused with, and which limits are only our judgement;
- it is short enough for a small model, and reading it never uses the receiver.

## AG. A service asks the local agent

**Given** a service such as Mycelis with a login of its own, and a model that the owner connected.
**When** it asks, waits, loses a reply and asks again, or lets the model scan.
**Then**
- it gets all that a person gets on the page, and waiting for an answer takes few requests;
- the same request with the same key asks once and scans once, also after a restart;
- each refusal says whether trying again helps;
- it never gets more than its login allows, whether it runs agents or not, and no scan starts that it did not allow.

## AH. Visuals that an agent shows

**Given** a person who asks an agent, or the station's own model, about a signal.
**When** the agent names a frequency or a record, with or without a visual.
**Then**
- the station picks the visual that fits the kind of signal: a map only for what says where it is, and others for analog
  broadcasts, for messages and for bursts;
- every value in it comes from the station's records. The agent adds none, and cannot name a record that is not there;
- one that does not fit is refused with the reason and with what fits, and one without data says why it is empty;
- the person can use it, and it leads to the records behind it;
- choosing, opening and using one never starts the receiver, and made-up data says so;
- no code of a remote is in it;
- the page shows it in the chat, under the answer, and the person can close it and bring it back; a connected agent gets a link to it.

## AI. Several radios

**Given** a station whose first radio works, and an owner who plugs in another one.
**When** they register it, and people, agents and duties ask for observations.
**Then**
- both radios work at the same time, and each does one thing at a time;
- a scan goes to the radio that was named, or to the first free one that can do it, and a duty stays with one radio;
- whoever waits for a busy radio holds up nobody who can use another one;
- each record, job, fault and stretch of the timeline says which radio it is about;
- a radio that fails or is unplugged changes nothing for the others, and its fault is not hidden behind them;
- each radio has an antenna of its own, and a change of one casts no doubt on what the others received;
- the emergency stop stops all of them, and ending a permission stops only its own work;
- an ID never passes to another radio, and records stay when a radio is removed;
- looking for radios opens none of them, and nothing registers itself;
- a station with one radio, its records and its clients go on as before.

## AJ. An RTL-SDR beside a HackRF

**Given** a station with a HackRF, and an RTL-SDR that an owner added.
**When** people, agents and duties ask for observations.
**Then**
- the RTL-SDR gets only what it can receive, and nothing waits for it that it can never do;
- everything that names it but lies outside of its range is refused, with the reason, before anything runs;
- its record says that it was an RTL-SDR, and which gain it had, and never shows a setting that such a radio does not have;
- its levels are never called unusual by comparing them with those of a HackRF;
- a radio is opened only if its whole serial fits, and one of two with the same serial is never guessed;
- a part of a spectrum that it did not receive is a hole, and not silence.

## AK. What is on the air now

**Given** a person who asks the local agent about the present, with the receiver free, in use or gone.
**When** the page asks the station to look first, which it does unless the owner or the person turned that off.
**Then**
- if a live view runs that they may see, the answer comes from what it shows now, and nothing is started;
- otherwise the station makes the scan that fits the question. After a scan of everything it listens shortly for aircraft, ships
  and sensors, or, asked for the strongest, looks closer at up to two places;
- what it could not listen for is said, and none heard is never none there;
- the visual that fits the new record appears in the chat, without the model asking for it;
- the model gets the looks measured, judged and ranked, with how many earlier scans had each signal;
- the answer says whether it comes from the live view, a new scan or older records, and when that was. That does not
  depend on the model;
- if the station cannot look, it says why, and does not pass off old records as new;
- without permission to scan it proposes the look, and a click starts it;
- a question about the past or about how something works uses the receiver for nothing;
- a program that does not ask for a look gets none, and the switch of the page allows nothing by itself.

## AQ. Limits that the owner sets

**Given** a station on a large or a small computer, and an owner who wants it to do more or less.
**When** they choose a size, change a single limit, or leave everything as it is.
**Then**
- without a change every limit is what it was before limits were settings;
- each limit has its value, its default, its range, its value in each size, and a sentence that says what it does;
- only an owner changes them, on the page, over the API or in the configuration file, and the latest change wins. Everyone who
  may observe sees them, and so do agents;
- a value outside of its range, an unknown name, and values that do not fit together are refused, and nothing changes;
- a change holds after a restart, applies to the next answer and the next observation, and changes nothing that runs;
- an answer that met a limit names it, with what was left out and where to change it;
- the station suggests a size from what it can measure, with its reasons, only to who may see the configuration. It changes
  nothing by itself;
- no limit gives a login more rights, plays another signal or touches the emergency stop.

## AS. What an FM station says about itself

**Given** someone who listens to an FM station, once or live, or an agent that does.
**When** the station sends its name, its kind of program and what is playing.
**Then**
- the page, the API and agents show it while it plays, and the record keeps it with the times;
- a station that sends none, and one that nobody listened to for text, are two different answers;
- the call sign says that it is worked out, and what was not received is absent. Nothing is guessed or repaired;
- it is text of a stranger: plain, bounded, marked as data for a model, and never a link;
- only FM radio is read, by listening as before, and what a cancelled session heard does not stay;
- reading it later never uses the receiver.

## AT. Watching television

**Given** a station whose radio can receive a whole television channel, and someone who wants to watch.
**When** they pick a channel, live or for a recording, or ask an agent to.
**Then**
- the picture with its sound plays in the browser, and whoever joins later sees it at once;
- the channel's programs have the numbers and names that a television shows, and each can be chosen;
- a recording is a video that starts at zero and says how long it is. Watching it again never uses the receiver;
- live, only what someone records is kept;
- no other frequency becomes a video, and an encrypted program stays closed and says so;
- nothing received is an answer with possible reasons, and never means that there is no television;
- video has its own limits on age and size, and `video_expired` is not “nothing was recorded”;
- a radio or a station that cannot do it says so before it starts;
- an agent gets the names as data that nobody checked, never the picture, and can show it to the person.

## AU. Pictures from the space station

**Given** someone who wants to see the pictures that the International Space Station sends on some days, live or later.
**When** they look for them while it passes, once or live, or ask an agent to.
**Then**
- a picture appears line by line, and whoever joins later sees what is there of it at once;
- the record keeps every picture that came, also one that began before or was cut off, and says how much of it arrived;
- what did not arrive stays empty. Nothing is filled in or repaired;
- no picture is an answer, and never means that none was sent. A record that did not look for any says neither;
- only the two frequencies of the space station are opened, and nobody can point it elsewhere;
- there is no sound: what is spoken there is never played, recorded or sent on;
- cancelling keeps nothing, and seeing a picture again never uses the receiver;
- an agent is told that there are pictures and shows them to the person. It does not see them.

## AV. Warnings of weather radio

**Given** someone who listens to NOAA weather radio, live or for a time, or an agent that asked for it.
**When** a warning, or the weekly test, is sent meanwhile.
**Then**
- it is there as text within seconds: what it is, for which counties, from whom and until when, live and in the record;
- a test is never shown as a warning;
- what was heard only once is marked as not confirmed, and corrected by the next copy;
- none heard is an answer, and never means that there is no warning. A record of anything else says neither;
- it says that the spoken words are only in the sound, and that this is no substitute for a warning receiver;
- cancelling keeps nothing, and reading it never uses the receiver.

## BA. A service keeps up with the outputs

**Given** a service that shows what the station has, and a station that gets newer.
**When** it reads the list of outputs, and later only what changed.
**Then**
- it learns every form of output, where the data of each is, how to show it, and what has to be said with it;
- it sees from one number in the status that there is something new, and gets only what came after the number that it knows;
- an output that this station cannot make now says so and why, and stored ones can still be read;
- an agent gets the same over MCP, and reading it never uses the receiver;
- an output that it does not know still has a name, a form and a page to link to.

## BB. The local agent uses the page

**Given** a person who asks the local agent on the page to play, watch, stop or open something, in everyday words.
**When** they say “play 90.3”, “let me hear that station”, “play the last recording”, “show me the planes live” or “stop”.
**Then**
- the player that fits, for sound or for television, opens in the chat and starts, without waiting for the model, and the model says what was opened;
- what uses the receiver starts by itself only if the person allowed it for this question. Otherwise a button waits for them;
- it runs with the login of the person, who can stop it, and it ends when they leave. The model gets no new right;
- a frequency that cannot be played opens nothing, and the reason comes from the band table;
- without the program, the permission or a free station it says which of them is missing, and opens nothing;
- if the browser wants a click before it plays sound, a button says so;
- the model gets a list of what this station can and cannot do now, made from its own tables, receiver and the person's login;
- “never transmits” is never given as a reason for not playing;
- schedules, settings, logins, data retention and the emergency stop stay with the person: the agent can only lead there;
- a program that does not ask for actions gets none.

## BC. A receiver on another computer

**Given** an owner with an RTL-SDR on another computer of their network, which `rtl_tcp` offers there.
**When** they add its address, and people, agents and duties ask for observations.
**Then**
- it does what an RTL-SDR on this computer can do, in the same queue, and its records name it;
- the station connects only to that address, only in a private network, and only to observe;
- only an owner can add one, and nobody without `audit` sees the address, also not in a fault or an event;
- its records say that nobody could check which radio it was, and never show an address as a serial;
- samples from before the radio was tuned are never taken for the new frequency;
- a source that is gone, busy or too slow is no broken radio, each has its own reason, and the other radios go on;
- the supply for an antenna amplifier stays off, whatever a recipe says.

## BD. The picture before the signal

**Given** someone who wants to see a channel, or the photos from space, and not how strong a signal is.
**When** they press Watch or Look live, and there is a picture, or none.
**Then**
- the place of the picture comes first and is large from the first moment, and the spectrum is folded up below it;
- without a picture, that place says why in plain words and what to do: no station, one that cannot be read, or one that is encrypted;
- it goes on trying, and the picture appears there as soon as it can;
- a view that shows only levels is not called watching, and over a television band it offers the channels themselves;
- the API and agents get the same reason, and “no station” never means that there is none;
- a link to something that this station cannot receive says what it takes.

## BE. Several broadcasts at once

**Given** a station with one radio, and someone who watches or hears a broadcast.
**When** they add another one, stop one, or a service does the same over the API.
**Then**
- if both lie in what the radio takes in, both play, and the radio was started once;
- each has its own stream, recording, record and end, and stopping one leaves the other;
- if it does not fit it waits, the station says why and what would help, and the first one is not disturbed;
- nobody sees or stops the broadcasts of someone else, and a revoked login ends only its own;
- a duty that waits already starts no later than without the added one;
- the emergency stop ends all of them, and a fault is reported once for the radio;
- one that fails alone, such as its video, ends alone, and the radio is not blamed;
- only what was asked for is read, and only public broadcasts;
- asking what fits never uses the radio, and following the answer works;
- two television channels side by side play together if the request says `make_room`. The radio moves only if everything on it belongs
  to that caller, the others stop for a moment, and that gap is in every stream and record that it touched, never filled in;
- without `make_room`, or beside the broadcast of someone else, it waits and nothing is disturbed.

## BF. A service starts what it shows

**Given** a system of agents with one login of the kind broker, and a person there who wants to hear, watch or see something new.
**When** it reads the list of outputs, asks the local agent, and gives an agent a grant.
**Then**
- the list names the recipes that make each output, the frequencies that can be chosen, and whether this login may start one
  itself, through a grant, or not at all;
- what the list says is what happens: a job made from it is accepted, records what was asked, and the stored output is where the
  list says it is;
- a station without a recipe or a radio for something says so, and offers no recipe that would be refused;
- the local agent tells a broker what it can have done. With `act` it gets the action, and an agent with a grant carries it out;
- the broker follows the live session of its agent, records in it and ends it;
- nothing of this lets a broker use the receiver itself, or gives anyone a new right.

## BG. Television that goes on

**Given** someone who watches a channel for longer than a few seconds, on a fast computer or a slow one.
**When** the computer keeps up with the radio, falls behind for a moment, or is too slow.
**Then**
- the picture goes on, from whichever moment they began and also after the station was gone for a moment;
- falling behind costs one gap, after which the picture goes on. It never makes the station get lost again and again;
- a computer that is too slow says so while someone watches, in the record, over the API and to agents, and neither the antenna nor the
  channel is blamed;
- a recording that has nothing yet says so at once, and the record says why there is no video;
- the channels that are offered come from every scan that covers them, and not only from the newest one, as [scenario BP](#bp-a-short-list-of-channels-that-stays-current) says. One line in a channel is no station;
- the owner can measure how fast the computer is without a radio.

## BH. Looking outside the station

**Given** a model of the owner's, and a question that the station's own data cannot answer.
**When** the owner lets it search the internet, and someone asks.
**Then**
- nothing leaves before an owner turned a place on, and only an owner can. It survives a restart, and works without a token;
- only a few words leave, never a position, a serial number, a code, the station's name or a record, and each search is shown
  word for word, also one that failed;
- what comes from outside is marked as such for the model and for the person, apart from what the station measured;
- after a search nothing starts by itself in that discussion, neither a scan nor a player, also if that was allowed. It is proposed, or
  waits for a click;
- searches have an end, a place that asks to wait is not asked meanwhile, and a redirect is not followed;
- a token goes only to the service it is for, and what may not be kept is not kept.

## BI. A recording that is easy to find and to delete

**Given** someone who records a part of what they hear or watch live.
**When** they stop recording, and later do not want it any more.
**Then**
- the page says that it is saved once the session ends, and one click ends it, saves it and opens the recording;
- an owner can delete the sound or the video for good, after confirming it. Nobody else can, whatever their level;
- the record stays with what was measured, and “deleted” is neither “expired” nor “nothing was recorded”, in the API too;
- an event names what was deleted and by whom, and repeating the request does no harm;
- deleting never uses the receiver.

## BK. Restarting a HackRF

**Given** a HackRF that receives nothing any more, and nobody near it.
**When** an owner, or a login with `manage`, restarts it.
**Then**
- only that board restarts, and jobs and duties wait until it is back;
- the answer says whether it came back, and if not, what to do;
- a radio that is working is not disturbed, and one that cannot be restarted says so. During an emergency stop nothing restarts;
- no agent can do it, and an event names who did.

## BM. Tools of your own

**Given** an owner with an MCP server, or another program that answers web requests, and a model.
**When** they register it, turn on some of its tools, and ask something that needs them.
**Then**
- only an owner can register one, change it or turn a tool on, and nothing connects before they ask it to;
- a tool is off until it is turned on, and then the model uses it by itself, or proposes a call that waits for a click;
- a click sends exactly what was shown, once, and nobody else can press it. No answer means that it is not known whether it was done;
- a tool that changed since the owner looked is off again, and the page says so;
- general words leave, and what was recorded only where the owner allowed it. Serial numbers and codes never do;
- the address is private unless the owner allowed another, a redirect is not followed, and a token goes only to its own address and is
  in no answer, record or log;
- the answer names the server and is marked as not measured here. After it nothing starts by itself in that discussion, and what was
  recorded goes nowhere else without a click;
- a server that is slow, broken or gone is named with the reason, the model answers without it, and no duty waits;
- a login that is not an owner's gets such tools only if the owner opened the server to them.

## BN. Agents arrange the dashboard

**Given** a person with the first page open, a model of their own, and an agent that may arrange.
**When** one of them asks for other panels, goes back, or resets the page.
**Then**
- panels of six kinds take the place of the visuals, on every open first page, and each is filled from the station's records;
- an agent sends only pointers. A value, a text or a pointer that a panel does not take is refused, and then nothing changes;
- a panel that cannot fit is refused with the reason, and one without data is shown and says why it is empty;
- the usual page has panels, too: the band of the first schedule, the situation, and what is worth a look now, by fixed rules that say why;
- a person can do all of it by hand: drag a panel to its place, pull its edge to size it, and drag a new one from a list. The same works with
  the keyboard and with a finger, and one step takes a drag back;
- in a free layout there are up to eight panels, each as large as someone made it, also for an agent;
- the chat is in reach without scrolling, on a computer and on a phone;
- the strip with the emergency stop, the receiver, what plays, whether the agent may scan, and the chat stay, whatever is asked for;
- it takes the scope `arrange`, which no level has. The local agent has it only if the person who asks has it;
- going back shows the view before, and a reset the usual page. Both work in words without a model that understands them, and a restart
  keeps the view;
- the journal has each change with what was asked for and by whom, apart from the evidence, and who may not see that login does not learn it;
- what is spoken is the station's own summary, never the words of an agent;
- the situation says `unknown` where nobody looked;
- nothing of this uses the receiver or plays anything, and a page that someone is using is not changed under their hands.

## BO. Talking with the station

**Given** someone with their hands full, a microphone, and a station whose owner turned speech on.
**When** they say what they want, listen to the answer, or do it while something plays.
**Then**
- what was said becomes the same question as if it had been typed, with the same login, limits and switches, and can do nothing more;
- a short answer is heard, and the page has the whole one with its sources. A figure that no source has is not heard as a fact;
- “play 90.3” is answered at once, by the station itself, and an action that waits for a click says so;
- what plays is silent while the microphone is open and quiet while the station speaks, and then as before. The receiver and recordings
  notice nothing of it;
- the sound of a voice is in no file, record, event or log. The words are in the discussion, apart from the evidence, and go with it;
- nobody can have the station speak a text of their own;
- speech that is off, still starting, busy or broken is named, typing goes on, and no duty waits for it;
- nothing here transmits, and no sound goes anywhere but to the page of the person who asked.

Turning it on:
- an owner does it on the page, also on a phone, and needs no terminal. The page says how much is downloaded, how far it is, and what went wrong;
- a download that breaks off goes on where it was, also after a restart, and only what has the right checksum is used;
- the part that hears and speaks never has a network, and the station gets no power over other programs for this;

Without a hand:
- the page listens all the time only after a press, and says so as long as it does. Closing it ends that;
- the station's agent has one name, which the page shows and the owner can change. Saying it first begins a question, however it is spelled;
- the station finds out how well it understands a name, and says so if it is often missed or an everyday word;
- with a wake word, only what follows it becomes a question. What people say to each other is in no answer and no log;
- without one, any voice that is loud enough counts, and the page does not listen while it plays or speaks itself;
- each microphone keeps its own way, and how loud a voice has to be;
- the summary of a view is heard if whoever arranged it asked for that, once, and only on a page that was open and used.

## BP. A short list of channels that stays current

**Given** a station with a radio, which may move, get another antenna, or stay where it is.
**When** someone wants to watch or listen, and looks at the channels that the page, the API or an agent offers.
**Then**
- only channels that arrive here or that someone keeps are offered, a few of them, the most useful first, and any other one can still be entered;
- a new one appears with the next scan. One that a single scan missed stays, and says so. One that three in a row missed goes;
- after another antenna was named, only what arrived since counts;
- the list says when the station last looked and whether it does so regularly. Nobody looked is not “nothing there”;
- a line in a television channel is no station, and a coarse look at everything takes nothing away;
- a channel that is on the air and could not be read is named apart, and not offered for some hours;
- a kept channel stays with its name, also when it does not arrive, and says that it does not. Only owners and logins with `manage` keep one;
- the page, the API and agents have the same list. Reading it never uses the receiver, and renewing it never interrupts what someone watches.

## BQ. Agents that know the page

**Given** a person who talks to the local agent, stations that arrive here, and an agent from elsewhere.
**When** they ask for a station by its name or number, for a visual, for something about what is on the page, or what that is.
**Then**
- a station opens by its name, its frequency, or its number on a television, also with “connect us to”. The names are those of the list
  of channels, and no others;
- a name that fits several stations or none opens nothing, and the answer says which there are;
- what may not be heard stays closed under every name and number, and nothing here transmits;
- “louder”, “mute”, “pause”, “full screen” and “record this” are about what plays on this page, at once, without the model, and say so if
  nothing plays. Muting leaves the receiver as it is;
- “next station” goes to the next one that arrives;
- a visual that is named opens from the records, without the receiver;
- asked what is on the page, the model gets it from the station, which looks up what the page points to. The page sends only names and
  IDs, a name that does not exist is refused, a record that is gone is left out, and none of it is kept;
- an agent from elsewhere reads the same description of screens, visuals, panels and actions, with what is arranged and runs live now, and
  sees nothing of a session that it may not see;
- nobody gets a right by any of this.
