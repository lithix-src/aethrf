/* An RTL-SDR on another computer, through rtl_tcp there.
 *
 * rtl_tcp greets with 12 bytes and then sends samples without a pause. It takes commands of 5
 * bytes and answers none. So nothing says when a new frequency is in force, or how old a sample is.
 *
 * The radio can count instead of receiving, for tests. Asking for that, and looking where in the
 * stream it begins, tells how long everything between here and there takes. From then on the place
 * of a sample in the stream says when it was received, because they come at a known rate. */
#include "radio.h"

#include <arpa/inet.h>
#include <errno.h>
#include <fcntl.h>
#include <math.h>
#include <netinet/in.h>
#include <netinet/tcp.h>
#include <poll.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <time.h>
#include <unistd.h>

#define BYTES_PER_S (2.0 * RATE_HZ)
#define ANSWER_S 3.0   /* For connecting and the greeting. */
#define TEST_S 1.5     /* For the numbers of a test to arrive. */
#define NUMBERS 64     /* So many in a row do not come by chance. */
#define AGAIN_S 20.0   /* The clocks differ, and the network changes. */
#define RESERVE_S 0.05 /* Tuning takes longer than beginning a test. */
#define SILENCE_S 2.0
#define TOO_LATE_S 2.0 /* Samples that are this late are not coming fast enough. */
#define DRIFT 2e-4     /* How much two clocks may differ. */

enum { TUNE = 1, RATE = 2, GAIN_BY_HAND = 3, GAIN = 4, TEST = 7, AGC = 8, BIAS = 14 };

static int sock = -1;
static uint32_t tuner, gains;
static unsigned char have[1 << 16];
static size_t from, to;   /* What of it is not used yet. */
static double place;      /* Bytes that arrived until to. */
static double zero, last; /* When the byte at place 0 was received at the latest, and when it was worked out. */
static double tested, seen; /* When a test was asked for, and the place where it began. */
static double fresh;        /* What is before this place is from another frequency. */

static double now(void)
{
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return (double) t.tv_sec + (double) t.tv_nsec / 1e9;
}

static int wrong(const char *what)
{
	fprintf(stderr, "network failed: %s\n", what);
	return 1;
}

/* Waits until the connection is ready. Returns 1 then, and 0 when it is too late or has to stop. */
static int ready(short events, double until)
{
	while (!stop) {
		double left = until - now();
		if (left <= 0)
			return 0;
		struct pollfd p = {.fd = sock, .events = events};
		int n = poll(&p, 1, (int) (left < 0.1 ? left * 1000 + 1 : 100));
		if (n > 0)
			return 1;
		if (n < 0 && errno != EINTR)
			return 0;
	}
	return 0;
}

/* Only a number is taken, so nothing is looked up here. The station did that and checked it. */
static int address(const char *text, struct sockaddr_storage *a, socklen_t *size)
{
	char host[64], *end;
	const char *colon = strrchr(text, ':');
	if (!colon || colon == text || (size_t) (colon - text) >= sizeof host)
		return 0;
	long port = strtol(colon + 1, &end, 10);
	if (end == colon + 1 || *end || port < 1 || port > 65535)
		return 0;
	memcpy(host, text, (size_t) (colon - text));
	host[colon - text] = 0;
	memset(a, 0, sizeof *a);
	size_t n = strlen(host);
	if (host[0] == '[' && host[n - 1] == ']') {
		struct sockaddr_in6 *six = (struct sockaddr_in6 *) a;
		host[n - 1] = 0;
		six->sin6_family = AF_INET6;
		six->sin6_port = htons((uint16_t) port);
		*size = sizeof *six;
		return inet_pton(AF_INET6, host + 1, &six->sin6_addr) == 1;
	}
	struct sockaddr_in *four = (struct sockaddr_in *) a;
	four->sin_family = AF_INET;
	four->sin_port = htons((uint16_t) port);
	*size = sizeof *four;
	return inet_pton(AF_INET, host, &four->sin_addr) == 1;
}

/* The station connected a radio whose link is protected, and passes on what is inside of it. */
static int inherited(void)
{
	int kind = 0;
	socklen_t n = sizeof kind;
	sock = 3;
	if (getsockopt(sock, SOL_SOCKET, SO_TYPE, &kind, &n) || kind != SOCK_STREAM || fcntl(sock, F_SETFL, O_NONBLOCK) || fcntl(sock, F_SETFD, FD_CLOEXEC)) {
		sock = -1;
		return wrong("no socket");
	}
	return 0;
}

static int connected(const char *where, double until)
{
	struct sockaddr_storage a;
	socklen_t size = 0;
	if (!address(where, &a, &size))
		return wrong("no IP address with a port");
	sock = socket(a.ss_family, SOCK_STREAM | SOCK_NONBLOCK | SOCK_CLOEXEC, 0);
	if (sock < 0)
		return wrong("no socket");
	int yes = 1, error = 0;
	socklen_t n = sizeof error;
	setsockopt(sock, IPPROTO_TCP, TCP_NODELAY, &yes, sizeof yes);
	if (connect(sock, (struct sockaddr *) &a, size) && errno != EINPROGRESS)
		return wrong("no answer");
	if (!ready(POLLOUT, until) || getsockopt(sock, SOL_SOCKET, SO_ERROR, &error, &n) || error)
		return wrong("no answer");
	return 0;
}

static int open_net(const char *where)
{
	double until = now() + ANSWER_S;
	if (strcmp(where, "fd:3") ? connected(where, until) : inherited())
		return 1;
	unsigned char hello[12];
	for (size_t got = 0; got < sizeof hello;) {
		if (!ready(POLLIN, until))
			return wrong("no greeting");
		ssize_t r = recv(sock, hello + got, sizeof hello - got, 0);
		if (r == 0 || (r < 0 && errno != EAGAIN && errno != EINTR))
			return wrong("ended");
		got += r > 0 ? (size_t) r : 0;
		if (memcmp(hello, "RTL0", got < 4 ? got : 4))
			return wrong("not rtl_tcp");
	}
	memcpy(&tuner, hello + 4, 4);
	memcpy(&gains, hello + 8, 4);
	tuner = ntohl(tuner);
	gains = ntohl(gains);
	return 0;
}

static int command(unsigned char what, uint32_t value)
{
	unsigned char out[5] = {what, (unsigned char) (value >> 24), (unsigned char) (value >> 16), (unsigned char) (value >> 8), (unsigned char) value};
	/* So little always fits, unless the other side is gone. */
	return send(sock, out, sizeof out, MSG_NOSIGNAL) == sizeof out ? 0 : wrong("ended");
}

/* Gets more samples once all that it has are used. */
static int more(void)
{
	double until = now() + SILENCE_S;
	for (;;) {
		if (!ready(POLLIN, until))
			return stop ? 1 : wrong("silent");
		ssize_t n = recv(sock, have, sizeof have, 0);
		if (n > 0) {
			from = 0;
			to = (size_t) n;
			break;
		}
		if (n == 0 || (errno != EAGAIN && errno != EINTR))
			return wrong("ended");
	}
	/* Each byte was received before it arrived here. The one that came fastest says most. */
	double at = now(), then = at - (place += (double) to) / BYTES_PER_S;
	zero += DRIFT * (at - last);
	last = at;
	if (then < zero)
		zero = then;
	return then - zero > TOO_LATE_S ? wrong("too slow") : 0;
}

/* The place of what is received once a command has an effect that is sent now. */
static double place_now(void) { return seen + (now() - tested) * BYTES_PER_S; }

/* Learns how long a command and its effect are on the way. */
static int test(void)
{
	int run = 0;
	unsigned char before = 0;
	if (command(TEST, 1))
		return 1;
	tested = last = now();
	zero = INFINITY;
	while (run < NUMBERS) {
		if (more())
			return 1;
		if (now() > tested + TEST_S)
			return wrong("no answer to a test");
		for (; from < to && run < NUMBERS; before = have[from++])
			run = have[from] == (unsigned char) (before + 1) ? run + 1 : 0;
	}
	seen = place - (double) (to - from) - run;
	fresh = place_now() + RESERVE_S * BYTES_PER_S;
	return command(TEST, 0);
}

static int prepare_net(int gain, int bias)
{
	/* From librtlsdr, which has them only for a radio that it opened. */
	static const int e4000[] = {-10, 15, 40, 65, 90, 115, 140, 165, 190, 215, 240, 290, 340, 420};
	static const int fc0012[] = {-99, -40, 71, 179, 192};
	static const int fc0013[] = {-99, -73, -65, -63, -60, -58, -54, 58, 61, 63, 65, 67, 68, 70, 71, 179, 181, 182, 184, 186, 188, 191, 197};
	static const int r82xx[] = {0, 9, 14, 27, 37, 77, 87, 125, 144, 157, 166, 197, 207, 229, 254, 280, 297, 328, 338, 364, 372, 386, 402, 421, 434, 439, 445, 480, 496};
	static const struct { const int *steps; uint32_t count; } known[] = {
		[1] = {e4000, sizeof e4000 / sizeof *e4000}, [2] = {fc0012, sizeof fc0012 / sizeof *fc0012},
		[3] = {fc0013, sizeof fc0013 / sizeof *fc0013}, [5] = {r82xx, sizeof r82xx / sizeof *r82xx},
		[6] = {r82xx, sizeof r82xx / sizeof *r82xx},
	};
	if (bias)
		return wrong("no supply for an antenna amplifier over a network");
	if (tuner >= sizeof known / sizeof *known || !known[tuner].steps || known[tuner].count != gains)
		return wrong("unknown tuner");
	return command(BIAS, 0) || command(RATE, RATE_HZ) || command(AGC, 0) || command(GAIN_BY_HAND, 1) ||
		command(GAIN, (uint32_t) closest(known[tuner].steps, (int) gains, gain)) || test();
}

static int tune_net(uint32_t hz)
{
	if ((now() > tested + AGAIN_S && test()) || command(TUNE, hz))
		return 1;
	fresh = place_now() + RESERVE_S * BYTES_PER_S;
	return 0;
}

static int begin_net(void) { return 0; } /* It never pauses. */

/* Leaves out what was received before the last tuning. */
static int skip(void)
{
	for (;;) {
		double at = place - (double) (to - from), old = fresh - at;
		if (from < to && old <= 0)
			return 0;
		if (from < to && old < (double) (to - from))
			from += (size_t) old / 2 * 2 + 2;
		else
			from = to;
		if (from >= to) {
			if (more())
				return 1;
			from = (size_t) fmod(place - (double) to, 2); /* I and Q come in turn. */
		}
	}
}

static int read_net(unsigned char *iq, int bytes)
{
	if (skip())
		return 1;
	for (int got = 0; got < bytes;) {
		if (from >= to && more())
			return 1;
		size_t n = to - from < (size_t) (bytes - got) ? to - from : (size_t) (bytes - got);
		memcpy(iq + got, have + from, n);
		from += n;
		got += (int) n;
	}
	return 0;
}

static int stream_net(void (*take)(unsigned char *from, uint32_t n, void *unused))
{
	if (skip())
		return 1;
	while (!stop) {
		take(have + from, (uint32_t) (to - from), NULL);
		from = to;
		if (more())
			return 1;
	}
	return 0;
}

static void cancel_net(void) {} /* It looks at stop by itself. */

static void close_net(void)
{
	if (sock >= 0)
		close(sock);
}

const struct radio net_radio = {
	.open = open_net, .prepare = prepare_net, .tune = tune_net, .begin = begin_net, .read = read_net,
	.stream = stream_net, .cancel = cancel_net, .close = close_net, .silence_ms = 3000,
};
