package logs

// Every kind of entry. docs/LOGS.md explains them to people, and a test compares the two.

// The station itself.
var (
	StationStarted = add(Kind{
		Code: "station_started", Part: Station, Level: Info, Seen: Everyone, Message: "The station started.",
	})
	StationStopped = add(Kind{
		Code: "station_stopped", Part: Station, Level: Info, Seen: Everyone, Message: "The station stopped as it was told.",
	})
	StationFailed = add(Kind{
		Code: "station_failed", Part: Station, Level: Error, Seen: Everyone, OverBy: "station_started", Message: "The station could not start or go on.",
		Means:  "The program ended by itself. Docker starts it again, and it may fail again for the same reason.",
		Advice: "Read error. It is mostly the configuration, a full disk, or a second station with the same data.",
	})
	Crashed = add(Kind{
		Code: "crashed", Part: Station, Level: Error, Seen: Everyone, Message: "The run before this one crashed.",
		Means:  "A mistake in the program ended it. The time until the restart was not observed, and the coverage shows it.",
		Advice: "Report error to the developers, with the version. The station goes on by itself.",
	})
	EndedAbruptly = add(Kind{
		Code: "ended_abruptly", Part: Station, Level: Warn, Seen: Everyone, Message: "The run before this one ended without stopping.",
		Means:  "Power loss, a killed process or too little memory. The station cannot tell which.",
		Advice: "If nobody cut the power, look at the computer's own log at that time.",
	})
	LogNotKept = add(Kind{
		Code: "log_not_kept", Part: Station, Level: Warn, Seen: Everyone, Message: "The log cannot be written to the disk.",
		Means:  "It is kept in memory, so a restart loses it. Observing goes on.",
		Advice: "Check the free space and the permissions of the data directory. The station tries again every minute.",
	})
	ClockWentBack = add(Kind{
		Code: "clock_went_back", Part: Station, Level: Warn, Seen: Everyone, Message: "The computer's clock went back.",
		Means:  "The station began a new session at the new time. How long it was away is unknown.",
		Advice: "Normal once after a start without a battery clock. If it repeats, check the computer's time service.",
	})
	TimeSkipped = add(Kind{
		Code: "time_skipped", Part: Station, Level: Warn, Seen: Everyone, Message: "Time passed that nobody observed.",
		Means:  "The computer slept, or its clock was set forward. The coverage shows the gap.",
		Advice: "Keep the computer from sleeping if the station is to watch all the time.",
	})
	DutyRetired = add(Kind{
		Code: "duty_retired", Part: Station, Level: Warn, Seen: Everyone, Message: "A duty no longer fits the configuration and was ended.",
		Means:  "It was made over the API or on the page, and its recipe is gone or has changed.",
		Advice: "Create the duty again with a recipe that exists.",
	})
	LimitsNotUsed = add(Kind{
		Code: "limits_not_used", Part: Station, Level: Warn, Seen: Everyone, Message: "The limits that the owner chose are not used.",
		Means:  "This version of the station allows less than the one that stored them. Those of the configuration hold.",
		Advice: "The owner can choose them again under Settings, Limits. detail says which one does not fit.",
	})
	RecipeLeftOut = add(Kind{
		Code: "recipe_left_out", Part: Station, Level: Warn, Seen: Everyone, Message: "A custom recipe is not used, because its name is taken.",
		Means:  "The configuration or the finder has a recipe with the same ID, and that one is used.",
		Advice: "Save the custom recipe under another ID.",
	})
)

// The receiver, with the programs that read messages, and what was asked of it.
var (
	ReceiverFault = add(Kind{
		Code: "receiver_fault", Part: Receiver, Level: Error, Seen: Everyone, OverBy: "receiver_recovered", Message: "The receiver does not work.",
		Means:  "An observation failed, for the reason in reason. It is written once and not for each new attempt.",
		Advice: "Follow detail. The reasons are explained in docs/workflows/OPERATE.md. The station keeps trying by itself.",
	})
	ReceiverRecovered = add(Kind{
		Code: "receiver_recovered", Part: Receiver, Level: Info, Seen: Everyone, Message: "The receiver works again.",
	})
	ReceiverRestarted = add(Kind{
		Code: "receiver_restarted", Part: Receiver, Level: Info, Seen: Everyone, Message: "Someone restarted the HackRF.",
	})
	ReceiverLate = add(Kind{
		Code: "receiver_late", Part: Receiver, Level: Warn, Seen: Everyone, Message: "The receiver returned long after its deadline.",
		Means:  "What it brought was thrown away. The next observation waits 30 s.",
		Advice: "If it repeats, unplug the board and plug it in again, without a hub if possible.",
	})
	ReceiverNotStopped = add(Kind{
		Code: "receiver_not_stopped", Part: Receiver, Level: Error, Seen: Everyone, Message: "The receiver did not stop in time while the station was stopping.",
		Means:  "The observation was lost. Its program was ended.",
		Advice: "Nothing, unless the board is not found after the restart. Then plug it in again.",
	})
	EvidenceRejected = add(Kind{
		Code: "evidence_rejected", Part: Receiver, Level: Error, Seen: Everyone, Message: "What the receiver brought cannot be true, and was not kept.",
		Means:  "It contradicts the station's clock, its mode or the settings. detail says how.",
		Advice: "After the computer slept, nothing. If it repeats, report it to the developers.",
	})
	ReceiverHeld = add(Kind{
		Code: "receiver_held", Part: Receiver, Level: Warn, Seen: Everyone, OverBy: "receiver_released", Message: "The owner stopped the receiver.",
		Means:  "The emergency stop. Nothing scans until the owner releases it, also after a restart.",
		Advice: "Only the owner can end it, on the page or with task station:release.",
	})
	ReceiverReleased = add(Kind{
		Code: "receiver_released", Part: Receiver, Level: Info, Seen: Everyone, Message: "The owner released the receiver.",
	})
	JobFailed = add(Kind{
		Code: "job_failed", Part: Receiver, Level: Warn, Seen: OwnJobs, Message: "A scan that someone asked for failed.",
		Means:  "There is no record of it. The failures of standing duties are only in receiver_fault.",
		Advice: "Look up reason as for receiver_fault. When the receiver works again, ask for the scan with a new key.",
	})
	JobExpired = add(Kind{
		Code: "job_expired", Part: Receiver, Level: Warn, Seen: OwnJobs, Message: "A scan that someone asked for did not start in time.",
		Means:  "The receiver was busy, held or broken for longer than the request allowed, or its access ended.",
		Advice: "Ask again with a longer start_within_seconds and a new key.",
	})
)

// The journal, which holds all records.
var (
	JournalWriteFailed = add(Kind{
		Code: "journal_write_failed", Part: Journal, Level: Error, Seen: Everyone, Message: "The journal could not be written.",
		Means:  "What doing names is not recorded. If that is evidence, this observation is lost.",
		Advice: "Check the free space of the disk first, then its health. Make a backup before any repair.",
	})
	JournalReadFailed = add(Kind{
		Code: "journal_read_failed", Part: Journal, Level: Error, Seen: Everyone, Message: "The journal could not be read.",
		Means:  "The station went on without what doing names, and tries again.",
		Advice: "If it repeats, check the disk, and restore a backup if the file is damaged.",
	})
)

// The API and the port.
var (
	RequestFailed = add(Kind{
		Code: "request_failed", Part: API, Level: Error, Seen: Auditors, Message: "A request failed inside the station.",
		Means:  "The caller got 500 internal. It was not their mistake.",
		Advice: "Look for a journal entry at the same time. Without one, report error to the developers.",
	})
	ClientGone = add(Kind{
		Code: "client_gone", Part: API, Level: Debug, Seen: Auditors, Message: "A caller went away before the answer was sent.",
	})
	LoginRefused = add(Kind{
		Code: "login_refused", Part: Network, Level: Warn, Seen: Auditors, Message: "Someone without a valid login was turned away.",
		Means:  "A program uses a wrong, revoked or expired secret, or none, or a stranger tried the port.",
		Advice: "If an agent of yours cannot connect, give it a new login. If nobody should reach the port, close it.",
	})
	PortOpen = add(Kind{
		Code: "port_open", Part: Network, Level: Info, Seen: Auditors, Message: "The network port is open.",
	})
	PortFailed = add(Kind{
		Code: "port_failed", Part: Network, Level: Error, Seen: Auditors, OverBy: "port_open", Message: "The network port is not open.",
		Means:  "The page and all agents are cut off. Observing goes on, and the station tries again.",
		Advice: "Another program may use the port, or the address or a TLS file may be wrong. error says which.",
	})
	ConnectionTrouble = add(Kind{
		Code: "connection_trouble", Part: Network, Level: Debug, Seen: Auditors, Message: "A connection broke before a request arrived.",
	})
)

// Agents and their tools.
var (
	AgentAccess = add(Kind{
		Code: "agent_access", Part: Agents, Level: Info, Seen: Auditors, Message: "Agent access was read or changed.",
	})
	AgentsCutOff = add(Kind{
		Code: "agents_cut_off", Part: Agents, Level: Warn, Seen: Auditors, Message: "Agent access is on, but no port is open.",
		Means:  "No agent can connect.",
		Advice: "Open the port, as docs/CLIENTS.md shows, or turn agent access off.",
	})
	ToolRefused = add(Kind{
		Code: "tool_refused", Part: Agents, Level: Info, Seen: Auditors, Message: "A tool refused what an agent asked for.",
	})
	ToolFailed = add(Kind{
		Code: "tool_failed", Part: Agents, Level: Error, Seen: Auditors, Message: "A tool for agents failed inside the station.",
		Means:  "The agent was told to repeat the call once. It was not its mistake.",
		Advice: "Look for request_failed or a journal entry at the same time. Without one, report error to the developers.",
	})
)

// The owner's model.
var (
	ModelReady = add(Kind{
		Code: "model_ready", Part: Models, Level: Info, Seen: Auditors, Message: "The connection to a model passed its test.",
	})
	ModelTestFailed = add(Kind{
		Code: "model_test_failed", Part: Models, Level: Warn, Seen: Auditors, OverBy: "model_ready", Message: "The connection to a model did not pass its test.",
		Means:  "The first check that failed is in doing, and why in reason.",
		Advice: "Open Settings, Models. The test says there what to do. docs/MODELS.md lists the reasons.",
	})
	AnswerFailed = add(Kind{
		Code: "answer_failed", Part: Models, Level: Warn, Seen: Auditors, Message: "The local agent gave no answer.",
		Means:  "The model or the way to it failed, for the reason in reason. Nothing of the question is in this log.",
		Advice: "Look up reason in docs/MODELS.md, and test the connection under Settings, Models.",
	})
	ModelAskedAgain = add(Kind{
		Code: "model_asked_again", Part: Models, Level: Info, Seen: Auditors, Message: "The model gave nothing that can be used, and was asked again.",
	})
	RadioKeysLost = add(Kind{
		Code: "radio_keys_unreadable", Part: Receiver, Level: Error, Seen: Auditors, Message: "The keys of radios on other computers cannot be read.",
		Means:  "The file radio-keys.json beside the journal is damaged. Those radios cannot be used until their keys are entered again.",
		Advice: "Delete the file, start the station again, and enter each key under Settings, Radios.",
	})
	ToolServerFailed = add(Kind{
		Code: "tool_server_failed", Part: Models, Level: Warn, Seen: Auditors, Message: "A tool server of the owner's could not be used.",
		Means:  "The way to it failed, for the reason in reason. connection is its name. Nothing of the call is in this log.",
		Advice: "Open Settings, Models, Tools of your own, and look at it again. docs/TOOL_SERVERS.md lists the reasons.",
	})
	AnswerLost = add(Kind{
		Code: "answer_lost", Part: Models, Level: Error, Seen: Auditors, Message: "An answer of the local agent could not be kept.",
		Means:  "The journal did not take it.",
		Advice: "Ask again. If it repeats, look for journal_write_failed.",
	})
	VoiceHeard = add(Kind{
		Code: "voice_heard", Part: Models, Level: Info, Seen: Auditors, Message: "Someone spoke, and it was turned into words.",
	})
	VoiceSwitched = add(Kind{
		Code: "voice_switched", Part: Models, Level: Info, Seen: Auditors, Message: "Someone turned speech on or off.",
	})
	VoicesReady = add(Kind{
		Code: "voices_ready", Part: Models, Level: Info, Seen: Auditors, Message: "The voices are complete, and the speech program loads them.",
	})
	VoicesFailed = add(Kind{
		Code: "voices_failed", Part: Models, Level: Warn, Seen: Auditors, OverBy: "voices_ready", Message: "The voices could not be downloaded or written.",
		Means:  "Speech is on and does not work yet. Typing works as before.",
		Advice: "Turn it on once more under Settings, Voice. What arrived is kept. docs/VOICE.md says which addresses it needs.",
	})
	VoiceFailed = add(Kind{
		Code: "voice_failed", Part: Models, Level: Warn, Seen: Auditors, OverBy: "voice_heard", Message: "The speech program did not do its work.",
		Means:  "It was still starting, was too slow, or has ended. Typing works as before.",
		Advice: "Wait a minute and try again. If it repeats, look at the container speech with docker compose logs, and read docs/VOICE.md.",
	})
)
