// What each reason for not observing means to someone who has never used a radio.

const plugged = 'Check the USB cable and power. On a PortaPack, choose HackRF mode. On Windows, the HackRF must be attached to WSL again after each replug: run "task usb:attach".';

const reasons = {
  usb_disconnected: ['Receiver disconnected', 'USB connection lost', plugged],
  device_not_found: ['Receiver disconnected', 'No HackRF found', plugged],
  device_identity_mismatch: ['Different receiver connected', 'A different HackRF was connected', 'Connect the original receiver, or accept the new one below if you replaced it on purpose.'],
  timeout: ['Receiver too slow', 'The receiver did not finish in time', 'Unplug the HackRF, wait a few seconds and plug it in again.'],
  unresponsive: ['Receiver stuck', 'The receiver stopped responding', 'Unplug the HackRF, wait a few seconds and plug it in again.'],
  tool_failure: ['Receiver failed', 'The scan program reported a failure', 'Unplug the HackRF and plug it in again. If this returns, read the station log.'],
  adapter_unavailable: ['No receiver software', 'This build cannot use a receiver', 'Install a station version that includes the HackRF receiver.'],
  tool_missing: ['Receiver software missing', 'A HackRF program is not installed', 'Install the HackRF tools, or use the container, which has them.'],
  adapter_error: ['Receiver software failed', 'The receiver software failed', 'Read the station log. The radio itself is not known to be at fault.'],
  access_denied: ['No permission to use the receiver', 'The station may not open the USB device', 'Give the station\'s user access to the HackRF: see "Without Docker" in the deployment guide.'],
  device_busy: ['Receiver in use elsewhere', 'Another program is using the HackRF', 'Close the other program that uses the HackRF.'],
  firmware_too_old: ['Receiver needs an update', 'The HackRF firmware is too old to sweep', 'Update the HackRF firmware to 2021.03.1 or newer. The guide is in the documentation.'],
  device_ambiguous: ['More than one receiver', 'Several HackRFs are connected', 'Leave only the station\'s first one connected until it has made a reading. Then add the others under Settings, Radios.'],
};

// What differs with an RTL-SDR.
const attached = 'Check the USB cable. On Windows, the radio must be attached to WSL again after each replug.';
const stick = {
  usb_disconnected: ['Receiver disconnected', 'USB connection lost', attached],
  device_not_found: ['Receiver disconnected', 'The RTL-SDR was not found', attached],
  tool_missing: ['Receiver software missing', 'The program for an RTL-SDR is not installed', 'Use the container, which has it, or build aetherrf-rtl.'],
  device_busy: ['Receiver in use elsewhere', 'Another program or a TV driver is using the RTL-SDR', 'Close the other program. On Linux, block the TV driver: see “Use several radios” in the documentation.'],
};

// What differs with one on another computer.
const far = {
  ...stick,
  source_unreachable: ['Receiver not reached', 'The other computer does not answer', 'Check that it is on, that rtl_tcp runs there, and that the network works. The radio itself is not known to be at fault.'],
  address_not_private: ['Address on the internet', 'Its name leads to the internet', 'The station connects only inside private networks. Correct the name in your router, or add the radio again with its IP address.'],
  source_not_trusted: ['Receiver not trusted', 'It could not prove that it is the right one', 'The station sent nothing. Check that share-radio runs on the other computer, and that its key is the one under Settings, Radios.'],
  network_too_slow: ['Network too slow', 'The samples came too late', 'The station needs about 5 MB each second from there. Use a cable, or a better Wi-Fi.'],
  device_busy: ['Receiver in use elsewhere', 'Another program is using the receiver', 'rtl_tcp serves one program at a time. Close the other one.'],
};

export const isFault = (reason) => reason in reasons || reason in far;

export function fault(reason, kind) {
  const own = { rtlsdr: stick, rtl_tcp: far }[kind] || {};
  if (own[reason] || (kind && kind !== 'hackrf' && reasons[reason])) {
    const [title, short, fix] = own[reason] || reasons[reason].map((words) => words.replaceAll('HackRF', 'RTL-SDR'));
    return { title, short, fix };
  }
  const [title, short, fix] = reasons[reason] || far[reason] || ['Receiver not available', reason ? reason.replaceAll('_', ' ') : 'Unknown cause', 'Read the station log for the cause.'];
  return { title, short, fix };
}

const gaps = {
  unclean_shutdown: 'The station lost power or crashed', planned_shutdown: 'The station was switched off',
  time_discontinuity: 'The computer slept or its clock was set', before_first_start: 'Before this station first ran',
  retention_expired: 'Older than the station keeps', future: 'Not yet', receiver_not_registered: 'Before this radio was added',
};
export const gap = (segment, kind) => gaps[segment.reason] || fault(segment.reason, kind).short;

const refusals = {
  emergency_stop: 'The emergency stop is in force.', adapter_unavailable: 'No radio of this station, or not the one that was chosen, can do this.',
  queue_full: 'Too many scans are already waiting. An owner can allow more under Settings, Limits.', receiver_busy: 'The receiver is busy right now.',
  start_deadline_passed: 'It could not start in time.', cancel_requested: 'It was stopped on request.', grant_expired: 'Its permission ran out.',
  grant_revoked: 'Its permission was revoked.', client_revoked: 'Its login was revoked.', invalid_evidence: 'The receiver returned readings that cannot be true, so none were kept.',
  journal_write_failed: 'The readings could not be saved.', profile_unavailable: 'Its recipe no longer exists.', override_not_allowed: 'Manual settings are no longer allowed.',
  follow_up_too_deep: 'Too many scans in a row led to one another. An owner can start it, or allow longer chains in the configuration.',
  live_finished: 'It was stopped, and what it measured is kept.', live_unattended: 'Nobody was watching any more, so it ended by itself. What it measured is kept.',
  live_time_limit: 'It reached the longest time this station allows. What it measured is kept. An owner can allow more under Settings, Limits.',
  made_way: 'It made way for someone who asked for the radio, and is taken up again afterwards.', round_ended: 'The refresh that it belonged to was ended.', permission_ended: 'The permission behind it ended.', station_moved: 'The station moved meanwhile, so it began anew.',
  forbidden: 'This login may not use its recipe.', budget_exhausted: 'The permission has no scans left.',
  unclean_shutdown: 'The station stopped during it.', planned_shutdown: 'The station was switched off during it.',
};
export const why = (reason) => refusals[reason] || `${fault(reason).short}.`;
