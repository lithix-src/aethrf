/* Receives with one RTL-SDR. The station runs it, because the usual programs open any frequency
 * for sound, and may open another radio than the one that was named. This one has two uses:
 *
 *   -r LOW:HIGH  measures how strong each frequency is, and prints rows as hackrf_sweep does.
 *                Samples do not leave the program.
 *   -f CENTER    writes samples to standard output, unsigned bytes, I and Q in turn. Only around
 *                public broadcasts or, with -u, where aircraft, ships, sensors or the space
 *                station's pictures are.
 *
 * With -d it opens the one on USB with that serial, and with -t the one that rtl_tcp offers at an
 * IP address and port.
 *
 * An RTL-SDR cannot transmit. The program writes no file, and never the memory of the radio. It
 * goes on until it has finished or gets SIGTERM. Exit code 0 means that nothing failed. */
#include "radio.h"

#include <fftw3.h>

#include <errno.h>
#include <math.h>
#include <pthread.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/time.h>
#include <time.h>
#include <unistd.h>

#define STEP_MHZ 2   /* What is used of the bandwidth. The edges fold into each other. */
#define PARTS 12     /* Bins per 2.4 MHz are a multiple of it, so that whole ones fill a step. */
#define DWELL 19200  /* Samples that one step measures: 8 ms. */
#define FINE 960     /* Points of the transform at least. Several make one bin. */
#define RING_BYTES (20u << 20) /* 4 seconds. */

/* The same places as in aetherrf-rx: where the center may be. */
static const struct { const char *use; long long low, high; } allowed[] = {
	{"", 87000000, 108000000},
	{"", 162000000, 162600000},
	{"adsb", 1089000000, 1091000000},
	{"ais", 161500000, 161900000},
	{"iss", 145450000, 145550000},
	{"iss", 437200000, 437300000},
	{"ism", 314600000, 314800000},
	{"ism", 319100000, 319300000},
	{"ism", 344600000, 344800000},
	{"ism", 389600000, 389800000},
	{"ism", 433520000, 433720000},
	{"ism", 914600000, 914800000},
};

static const struct radio *radio = &usb_radio;
volatile sig_atomic_t stop;

static void on_signal(int number)
{
	(void) number;
	stop = 1;
}

long long now_ms(void)
{
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.tv_sec * 1000LL + t.tv_nsec / MHZ;
}

int failed(const char *what, int result)
{
	if (result >= 0)
		return 0;
	fprintf(stderr, "%s failed: %d\n", what, result);
	return 1;
}

int closest(const int *steps, int count, int wanted)
{
	int best = steps[0];
	for (int i = 1; i < count; i++)
		if (abs(steps[i] - wanted) < abs(best - wanted))
			best = steps[i];
	fprintf(stderr, "Tuner gain: %d tenths of a dB\n", best);
	return best;
}

/* Scanning. */

static float window[2 * FINE];
static fftwf_complex *bins;
static fftwf_plan plan;
static int points;

/* Adds the power of one step to sum, for each point of the transform. */
static void measure(const unsigned char *iq, double *sum)
{
	double mean[2] = {0, 0};
	for (int k = 0; k < DWELL; k++) {
		mean[0] += iq[2 * k];
		mean[1] += iq[2 * k + 1];
	}
	mean[0] /= DWELL; /* A constant is not a signal but the radio's own. */
	mean[1] /= DWELL;
	memset(sum, 0, sizeof *sum * (size_t) points);
	int times = 0;
	for (int at = 0; at + points <= DWELL; at += points / 2, times++) {
		for (int k = 0; k < points; k++) {
			bins[k][0] = window[k] * (float) (iq[2 * (at + k)] - mean[0]);
			bins[k][1] = window[k] * (float) (iq[2 * (at + k) + 1] - mean[1]);
		}
		fftwf_execute(plan);
		for (int k = 0; k < points; k++)
			sum[k] += (double) bins[k][0] * bins[k][0] + (double) bins[k][1] * bins[k][1];
	}
	for (int k = 0; k < points; k++)
		sum[k] /= times;
}

static void print_row(long long low, int fft, const double *sum)
{
	char stamp[32];
	struct timeval t;
	struct tm utc;
	gettimeofday(&t, NULL);
	gmtime_r(&t.tv_sec, &utc);
	strftime(stamp, sizeof stamp, "%Y-%m-%d, %H:%M:%S", &utc);
	printf("%s.%06ld, %lld, %lld, %.2f, %d", stamp, (long) t.tv_usec, low, low + STEP_MHZ * MHZ, (double) RATE_HZ / fft, fft);
	int each = points / fft, first = points - points / PARTS * 5; /* 1 MHz below the center. */
	for (int b = 0; b < fft / PARTS * 10; b++) {
		double power = 1e-12;
		for (int k = 0; k < each; k++)
			power += sum[(first + b * each + k) % points];
		printf(", %.2f", 10 * log10(power));
	}
	putchar('\n');
}

static int scan(long long low, long long high, int fft, long long passes)
{
	static unsigned char iq[2 * DWELL];
	static double sum[2 * FINE];
	points = (FINE + fft - 1) / fft * fft;
	bins = fftwf_alloc_complex((size_t) points);
	plan = fftwf_plan_dft_1d(points, bins, bins, FFTW_FORWARD, FFTW_ESTIMATE);
	if (!bins || !plan)
		return failed("fftwf_plan_dft_1d()", -1);
	/* So that a carrier of full scale is about 0 dB when the points around it are added up. */
	for (int k = 0; k < points; k++)
		window[k] = (float) ((0.5 - 0.5 * cos(2 * M_PI * k / points)) / (127.5 * points * 0.5 * sqrt(1.5)));
	long long done = 0, began = now_ms();
	while (!stop && (passes == 0 || done < passes)) {
		long long mhz = low;
		for (; mhz < high && !stop; mhz += STEP_MHZ) {
			if (radio->tune((uint32_t) ((mhz + STEP_MHZ / 2) * MHZ)))
				return 1;
			if (radio->read(iq, sizeof iq)) {
				if (stop)
					break;
				return 1;
			}
			measure(iq, sum);
			print_row(mhz * MHZ, fft, sum);
		}
		if (fflush(stdout)) {
			fprintf(stderr, "writing failed: %s\n", strerror(errno));
			return 1;
		}
		done += mhz >= high;
	}
	fprintf(stderr, "Total sweeps: %lld in %.2f seconds\n", done, (double) (now_ms() - began) / 1000);
	return 0;
}

/* Samples. */

static unsigned char *ring;
static size_t head, used; /* Where to read, and how much there is. */
static unsigned lost;     /* Transfers that found the ring full. */
static unsigned long long arrived;
static int ended;
static pthread_mutex_t lock = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t data = PTHREAD_COND_INITIALIZER;

static void on_samples(unsigned char *from, uint32_t n, void *unused)
{
	(void) unused;
	pthread_mutex_lock(&lock);
	arrived += n;
	if (RING_BYTES - used < n) {
		lost++;
	} else {
		size_t tail = (head + used) % RING_BYTES;
		size_t first = n < RING_BYTES - tail ? n : RING_BYTES - tail;
		memcpy(ring + tail, from, first);
		memcpy(ring, from + first, n - first);
		used += n;
	}
	pthread_cond_signal(&data);
	pthread_mutex_unlock(&lock);
}

static void *receive(void *unused)
{
	(void) unused;
	int result = radio->stream(on_samples);
	pthread_mutex_lock(&lock);
	ended = 1;
	pthread_cond_signal(&data);
	pthread_mutex_unlock(&lock);
	if (!stop && result < 0) /* Otherwise it was said already. */
		failed("rtlsdr_read_async()", result);
	return NULL;
}

/* Copies samples to standard output until it is told to stop. Returns 0 then. */
static int copy(void)
{
	unsigned long long before = 0;
	long long last = now_ms();
	while (!stop) {
		struct timespec until;
		clock_gettime(CLOCK_REALTIME, &until);
		until.tv_nsec += 100 * MHZ;
		until.tv_sec += until.tv_nsec / 1000000000;
		until.tv_nsec %= 1000000000;
		pthread_mutex_lock(&lock);
		if (used == 0 && !ended)
			pthread_cond_timedwait(&data, &lock, &until);
		size_t n = used < RING_BYTES - head ? used : RING_BYTES - head;
		unsigned long long seen = arrived;
		int over = ended;
		pthread_mutex_unlock(&lock);
		if (seen != before) {
			before = seen;
			last = now_ms();
		} else if (n == 0 && (over || now_ms() - last > radio->silence_ms)) {
			if (!over)
				fprintf(stderr, "Couldn't transfer any data for %d ms.\n", radio->silence_ms);
			return !stop;
		}
		if (n == 0)
			continue;
		ssize_t wrote = write(STDOUT_FILENO, ring + head, n < 262144 ? n : 262144);
		if (wrote < 0) {
			if (errno == EINTR)
				continue;
			fprintf(stderr, "writing failed: %s\n", strerror(errno));
			return 1;
		}
		pthread_mutex_lock(&lock);
		head = (head + (size_t) wrote) % RING_BYTES;
		used -= (size_t) wrote;
		pthread_mutex_unlock(&lock);
	}
	return 0;
}

static int samples(long long hz)
{
	pthread_t receiver;
	ring = malloc(RING_BYTES);
	if (!ring)
		return failed("malloc()", -1);
	if (radio->tune((uint32_t) hz) || radio->begin())
		return 1;
	if (pthread_create(&receiver, NULL, receive, NULL))
		return failed("pthread_create()", -1);
	int bad = copy();
	stop = 1;
	/* It only has an effect once reading has begun, so it is repeated. */
	for (int i = 0; i < 100; i++) {
		pthread_mutex_lock(&lock);
		int over = ended;
		pthread_mutex_unlock(&lock);
		if (over)
			break;
		radio->cancel();
		usleep(10000);
	}
	/* What was lost on USB nobody counts. */
	if (lost)
		fprintf(stderr, "Lost samples: %u times\n", lost);
	else
		fprintf(stderr, "Lost samples: unknown\n");
	return bad;
}

static int number(const char *text, char end_with, long long low, long long high, long long *out, const char **rest)
{
	char *end;
	errno = 0;
	*out = strtoll(text, &end, 10);
	if (rest)
		*rest = end + 1;
	return errno || end == text || *end != end_with || *out < low || *out > high;
}

int main(int argc, char **argv)
{
	const char *where = NULL, *use = "", *rest = "";
	long long hz = 0, low = 0, high = 0, fft = 0, passes = 0, gain = -1000, bias = -1;
	int opt, bad = 0, radios = 0;
	while ((opt = getopt(argc, argv, "d:t:g:p:r:n:N:f:u:")) != -1) {
		switch (opt) {
		case 'd': where = optarg; radios++; break;
		case 't': where = optarg; radios++; radio = &net_radio; break;
		case 'g': bad |= number(optarg, 0, -100, 2000, &gain, NULL); break;
		case 'p': bad |= number(optarg, 0, 0, 1, &bias, NULL); break;
		case 'r': bad |= number(optarg, ':', 24, 1765, &low, &rest) || number(rest, 0, 25, 1766, &high, NULL); break;
		case 'n': bad |= number(optarg, 0, PARTS, FINE, &fft, NULL) || fft % PARTS; break;
		case 'N': bad |= number(optarg, 0, 1, 1000, &passes, NULL); break;
		case 'f': bad |= number(optarg, 0, 24 * MHZ, 1766 * MHZ, &hz, NULL); break;
		case 'u': use = optarg; bad |= !*use; break;
		default: bad = 1;
		}
	}
	/* Nothing has a default, so that the station always says what it wants. */
	int scans = high && fft, fits = scans ? !hz && !*use && low < high : hz && !high && !fft && !passes;
	if (bad || optind != argc || radios != 1 || !*where || gain == -1000 || bias < 0 || !fits) {
		fprintf(stderr, "argument error\nusage: aetherrf-rtl {-d SERIAL | -t IP:PORT} -g TENTHS_DB -p 0|1 "
			"{-r LOW_MHZ:HIGH_MHZ -n BINS [-N PASSES] | -f CENTER_HZ [-u adsb|ais|ism|iss]}\n");
		return 2;
	}
	int open = scans;
	for (size_t i = 0; i < sizeof allowed / sizeof *allowed; i++)
		open |= !strcmp(use, allowed[i].use) && hz >= allowed[i].low && hz <= allowed[i].high;
	if (!open) {
		fprintf(stderr, "argument error: %lld Hz is not open for this use\n", hz);
		return 2;
	}

	struct sigaction act;
	memset(&act, 0, sizeof act);
	act.sa_handler = on_signal; /* Without SA_RESTART, so that a waiting write ends. */
	sigaction(SIGTERM, &act, NULL);
	sigaction(SIGINT, &act, NULL);
	signal(SIGPIPE, SIG_IGN);

	int result = radio->open(where) || radio->prepare((int) gain, (int) bias);
	if (!result && scans)
		result = radio->begin() || scan(low, high, (int) fft, passes);
	else if (!result)
		result = samples(hz);
	radio->close();
	return result;
}
