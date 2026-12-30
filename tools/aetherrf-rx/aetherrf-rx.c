/* Receives samples around one public radio or television station, or around the frequencies on which
 * aircraft and ships broadcast their position, sensors and remotes send, or the space station sends pictures, and writes
 * them to standard output until it gets
 * SIGTERM. The station runs it to listen and to read those messages, because
 * hackrf_transfer, which could do the same, can also transmit. This program calls no
 * function that transmits, writes no file, and refuses every frequency outside of the bands
 * below.
 *
 * Output: signed bytes, I and Q in turn. The last line on standard error says how often
 * samples were lost. Exit code 0 means that it was told to stop and nothing had failed. */
#include <libhackrf/hackrf.h>

#include <errno.h>
#include <pthread.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

/* Where the center may be: FM radio and NOAA weather radio, with some room, because the
 * receiver is tuned a little below the station. internal/bands decides about stations. */
static const struct { long long low, high; } allowed[] = {
	{87000000, 108000000},
	{162000000, 162600000},
};

/* With -u it is one of the ranges of that use instead, and nothing else. Aircraft send on
 * 1090 MHz, ships on 161.975 and 162.025 MHz, and sensors and remotes around 315, 319.5, 345,
 * 390, 433.92 and 915 MHz. The space station sends pictures on 145.8 and 437.55 MHz, and only
 * where these are received best is open: 300 kHz below. */
static const struct { const char *name, *who; long long low, high; } uses[] = {
	{"adsb", "aircraft send their messages", 1089000000, 1091000000},
	{"ais", "ships send their messages", 161500000, 161900000},
	{"ism", "sensors and remotes send their messages", 314600000, 314800000},
	{"ism", "sensors and remotes send their messages", 319100000, 319300000},
	{"ism", "sensors and remotes send their messages", 344600000, 344800000},
	{"ism", "sensors and remotes send their messages", 389600000, 389800000},
	{"ism", "sensors and remotes send their messages", 433520000, 433720000},
	{"ism", "sensors and remotes send their messages", 914600000, 914800000},
	{"iss", "the space station sends its pictures", 145450000, 145550000},
	{"iss", "the space station sends its pictures", 437200000, 437300000},
};
/* With -u tv it is 300 kHz below the middle of one of the television channels 2 to 36, which
 * are 6 MHz wide. At 20 MS/s it is the border between two of them, so that both are received, and
 * nothing else. These are where the first channel of each block begins, and the last ends. */
static const struct { long long low, high; } television[] = {
	{54000000, 72000000},
	{76000000, 88000000},
	{174000000, 216000000},
	{470000000, 608000000},
};

#define USES (sizeof uses / sizeof *uses)

#define PAIR_RATE 20000000     /* For two television channels side by side. */
#define RING_SECONDS 4
#define SILENCE_MS 1000        /* This long without data is a failure. */

static unsigned char *ring;
static size_t ring_bytes;
static size_t head, used; /* Where to read, and how much there is. */
static unsigned lost;     /* Transfers that found the ring full. */
static int in_one_piece;  /* Whoever reads needs a long part without a hole more than a short hole. */
static int full;          /* With that: nothing is taken until half of the ring is free. */
static unsigned long long arrived;
static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t data = PTHREAD_COND_INITIALIZER;
static volatile sig_atomic_t stop;

static void on_signal(int number)
{
	(void) number;
	stop = 1;
}

static int on_samples(hackrf_transfer *t)
{
	size_t n = (size_t) t->valid_length;
	pthread_mutex_lock(&lock);
	arrived += n;
	if (ring_bytes - used < n)
		full = 1;
	else if (!in_one_piece || used < ring_bytes / 2)
		full = 0;
	if (full) {
		lost++;
	} else {
		size_t tail = (head + used) % ring_bytes;
		size_t first = n < ring_bytes - tail ? n : ring_bytes - tail;
		memcpy(ring + tail, t->buffer, first);
		memcpy(ring, t->buffer + first, n - first);
		used += n;
	}
	pthread_cond_signal(&data);
	pthread_mutex_unlock(&lock);
	return 0;
}

static long long now_ms(void)
{
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.tv_sec * 1000LL + t.tv_nsec / 1000000;
}

/* Returns what can be read in one piece, waiting for up to 100 ms. */
static size_t next_piece(unsigned long long *seen)
{
	struct timespec until;
	clock_gettime(CLOCK_REALTIME, &until);
	until.tv_nsec += 100000000;
	if (until.tv_nsec >= 1000000000) {
		until.tv_sec++;
		until.tv_nsec -= 1000000000;
	}
	pthread_mutex_lock(&lock);
	if (used == 0)
		pthread_cond_timedwait(&data, &lock, &until);
	size_t n = used < ring_bytes - head ? used : ring_bytes - head;
	*seen = arrived;
	pthread_mutex_unlock(&lock);
	return n < 262144 ? n : 262144;
}

/* Copies samples to standard output until it is told to stop. Returns 0 then. */
static int copy(hackrf_device *device)
{
	unsigned long long seen = 0, before = 0;
	long long last = now_ms();
	while (!stop) {
		size_t n = next_piece(&seen);
		if (seen != before) {
			before = seen;
			last = now_ms();
		} else if (n == 0 && now_ms() - last > SILENCE_MS) {
			fprintf(stderr, "Couldn't transfer any data for one second.\n");
			return 1;
		}
		if (n == 0) {
			int state = hackrf_is_streaming(device);
			if (state != HACKRF_TRUE && !stop) {
				fprintf(stderr, "hackrf_is_streaming() result: %s (%d)\n", hackrf_error_name(state), state);
				return 1;
			}
			continue;
		}
		ssize_t wrote = write(STDOUT_FILENO, ring + head, n);
		if (wrote < 0) {
			if (errno == EINTR)
				continue;
			fprintf(stderr, "writing failed: %s\n", strerror(errno));
			return 1;
		}
		pthread_mutex_lock(&lock);
		head = (head + (size_t) wrote) % ring_bytes;
		used -= (size_t) wrote;
		pthread_mutex_unlock(&lock);
	}
	return 0;
}

/* The board counts the times that USB was too slow to take its samples. Old firmware cannot
 * tell, and then nobody knows. */
static void report_lost(hackrf_device *device)
{
	hackrf_m0_state state;
	pthread_mutex_lock(&lock);
	unsigned here = lost;
	pthread_mutex_unlock(&lock);
	if (hackrf_get_m0_state(device, &state) == HACKRF_SUCCESS)
		fprintf(stderr, "Lost samples: %u times\n", here + state.num_shortfalls);
	else
		fprintf(stderr, "Lost samples: unknown\n");
}

static int must(const char *what, int result)
{
	if (result == HACKRF_SUCCESS)
		return 0;
	fprintf(stderr, "%s failed: %s (%d)\n", what, hackrf_error_name(result), result);
	return 1;
}

static int number(const char *text, long long low, long long high, long long *out)
{
	char *end;
	errno = 0;
	*out = strtoll(text, &end, 10);
	return errno || end == text || *end || *out < low || *out > high;
}

/* The rate says whether one channel is wanted, or two. */
static int is_television(long long hz, long long rate)
{
	if (rate == PAIR_RATE) {
		for (size_t i = 0; i < sizeof television / sizeof *television; i++)
			if (hz > television[i].low && hz < television[i].high)
				return (hz - television[i].low) % 6000000 == 0;
		return 0;
	}
	for (size_t i = 0; i < sizeof television / sizeof *television; i++)
		if (hz > television[i].low && hz < television[i].high)
			return (hz + 300000 - television[i].low) % 6000000 == 3000000;
	return 0;
}

static int usage(void)
{
	fprintf(stderr, "argument error\nusage: aetherrf-rx -d SERIAL -f CENTER_HZ -s RATE_HZ -b FILTER_HZ "
		"-l LNA_DB -g VGA_DB -a 0|1 -p 0|1 [-u adsb|ais|ism|tv|iss]\n"
		"       aetherrf-rx -d SERIAL -o|-r\n");
	return 2;
}

/* With 'o', switches the amplifier and the supply of the antenna off while the board rests. The station
 * does that before a scan, because hackrf_sweep does it while it sweeps. With 'r', restarts the
 * board, which then leaves the USB for a moment. Both receive nothing. */
static int only(const char *serial, int what)
{
	hackrf_device *device = NULL;
	if (must("hackrf_init()", hackrf_init()))
		return 1;
	int failed = must("hackrf_open()", hackrf_open_by_serial(serial, &device));
	if (!failed && what == 'r') {
		failed = must("hackrf_reset()", hackrf_reset(device));
		hackrf_close(device); /* It may be gone already. */
	} else if (!failed) {
		failed = must("hackrf_set_amp_enable()", hackrf_set_amp_enable(device, 0)) ||
			must("hackrf_set_antenna_enable()", hackrf_set_antenna_enable(device, 0));
		failed |= must("hackrf_close()", hackrf_close(device));
	}
	hackrf_exit();
	if (!failed)
		fprintf(stderr, what == 'r' ? "The HackRF restarts.\n" : "The amplifier and the antenna's supply are off.\n");
	return failed;
}

int main(int argc, char **argv)
{
	const char *serial = NULL;
	long long hz = 0, rate = 0, filter = 0, lna = -1, vga = -1, amp = -1, bias = -1;
	int opt, bad = 0, alone = 0;
	const char *use = NULL;
	while ((opt = getopt(argc, argv, "d:f:s:b:l:g:a:p:u:or")) != -1) {
		switch (opt) {
		case 'd': serial = optarg; break;
		case 'f': bad |= number(optarg, 1000000, 6000000000LL, &hz); break;
		case 's': bad |= number(optarg, 2000000, 20000000, &rate); break;
		case 'b': bad |= number(optarg, 1750000, 28000000, &filter); break;
		case 'l': bad |= number(optarg, 0, 40, &lna); break;
		case 'g': bad |= number(optarg, 0, 62, &vga); break;
		case 'a': bad |= number(optarg, 0, 1, &amp); break;
		case 'p': bad |= number(optarg, 0, 1, &bias); break;
		case 'o':
		case 'r': alone = opt; break;
		case 'u':
			use = optarg;
			break;
		default: bad = 1;
		}
	}
	if (alone) /* Only with a serial, and with nothing else. */
		return bad || argc != 4 || !serial ? usage() : only(serial, alone);
	/* Nothing has a default, so that the station always says what it wants. */
	if (bad || optind != argc || !serial || !hz || !rate || !filter || lna < 0 || vga < 0 || amp < 0 || bias < 0)
		return usage();
	int open = 0;
	const char *who = NULL;
	for (size_t i = 0; use && i < USES; i++) {
		if (strcmp(use, uses[i].name))
			continue;
		who = uses[i].who;
		open |= hz >= uses[i].low && hz <= uses[i].high;
	}
	if (use && !strcmp(use, "tv")) {
		if (!is_television(hz, rate)) {
			fprintf(stderr, "argument error: %lld Hz is not where %s received\n", hz,
				rate == PAIR_RATE ? "two television channels are" : "a television channel is");
			return 2;
		}
		who = "television";
		in_one_piece = 1; /* Every hole makes the decoder look for the station again. */
		open = 1;
	}
	if (use && !who)
		return usage();
	if (use && !open) {
		fprintf(stderr, "argument error: %lld Hz is not where %s\n", hz, who);
		return 2;
	}
	for (size_t i = 0; !use && i < sizeof allowed / sizeof *allowed; i++)
		open |= hz >= allowed[i].low && hz <= allowed[i].high;
	if (!open) {
		fprintf(stderr, "argument error: %lld Hz is not in a public broadcast band\n", hz);
		return 2;
	}

	struct sigaction act;
	memset(&act, 0, sizeof act);
	act.sa_handler = on_signal; /* Without SA_RESTART, so that a waiting write ends. */
	sigaction(SIGTERM, &act, NULL);
	sigaction(SIGINT, &act, NULL);
	signal(SIGPIPE, SIG_IGN);

	ring_bytes = (size_t) rate * 2 * RING_SECONDS;
	ring = malloc(ring_bytes);
	if (!ring) {
		fprintf(stderr, "malloc failed: no memory\n");
		return 1;
	}
	hackrf_device *device = NULL;
	if (must("hackrf_init()", hackrf_init()))
		return 1;
	if (must("hackrf_open()", hackrf_open_by_serial(serial, &device))) {
		hackrf_exit();
		return 1;
	}
	int failed = must("hackrf_set_sample_rate()", hackrf_set_sample_rate(device, (double) rate)) ||
		must("hackrf_set_baseband_filter_bandwidth()", hackrf_set_baseband_filter_bandwidth(device, (uint32_t) filter)) ||
		must("hackrf_set_freq()", hackrf_set_freq(device, (uint64_t) hz)) ||
		must("hackrf_set_amp_enable()", hackrf_set_amp_enable(device, (uint8_t) amp)) ||
		must("hackrf_set_antenna_enable()", hackrf_set_antenna_enable(device, (uint8_t) bias)) ||
		must("hackrf_set_lna_gain()", hackrf_set_lna_gain(device, (uint32_t) lna)) ||
		must("hackrf_set_vga_gain()", hackrf_set_vga_gain(device, (uint32_t) vga)) ||
		must("hackrf_start_rx()", hackrf_start_rx(device, on_samples, NULL));
	if (!failed) {
		failed = copy(device);
		report_lost(device);
		hackrf_stop_rx(device);
	}
	hackrf_close(device);
	hackrf_exit();
	return failed;
}
