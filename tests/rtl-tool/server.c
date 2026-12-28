/* Stands in for rtl_tcp with an RTL-SDR, for net.sh. It listens on 127.0.0.1 and serves one caller.
 *
 *   server PORT HOW [LATE_MS]
 *
 * HOW: ok, busy (never greets), other (is not rtl_tcp), silent, ends (after a second), slow (sends
 * less than comes in), odd (sends odd numbers of bytes), tuner (one that nobody knows),
 * untested (does not count). Each sample is
 * made for the frequency that was in force when it was received, and leaves LATE_MS later. */
#include <arpa/inet.h>
#include <math.h>
#include <netinet/tcp.h>
#include <poll.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <time.h>
#include <unistd.h>

#define TONE_HZ 98500000.0
#define LEVEL 12.0
#define BUNCH 262144 /* As rtl_tcp has it: 55 ms. */
#define QUEUE 64

static struct { unsigned char iq[BUNCH]; double due; } queue[QUEUE];

static double now(void)
{
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return (double) t.tv_sec + (double) t.tv_nsec / 1e9;
}

int main(int argc, char **argv)
{
	const char *how = argc > 2 ? argv[2] : "ok";
	double late = argc > 3 ? atof(argv[3]) / 1000 : 0;
	int yes = 1, l = socket(AF_INET, SOCK_STREAM, 0);
	struct sockaddr_in a = {.sin_family = AF_INET, .sin_port = htons((uint16_t) atoi(argv[1])), .sin_addr = {htonl(INADDR_LOOPBACK)}};
	setsockopt(l, SOL_SOCKET, SO_REUSEADDR, &yes, sizeof yes);
	if (bind(l, (struct sockaddr *) &a, sizeof a) || listen(l, 1))
		return 1;
	if (!strcmp(how, "busy"))
		pause();
	int s = accept(l, NULL, NULL);
	setsockopt(s, IPPROTO_TCP, TCP_NODELAY, &yes, sizeof yes);
	if (!strcmp(how, "other")) {
		dprintf(s, "SSH-2.0-something else\r\n");
		pause();
	}
	uint32_t hello[3] = {0, htonl(!strcmp(how, "tuner") ? 9 : 5), htonl(29)};
	memcpy(hello, "RTL0", 4);
	if (write(s, hello, sizeof hello) != sizeof hello)
		return 1;
	/* The frequency changes in the middle of a bunch, as with a radio. Until the rate is set it is another. */
	double rate = 2048000, hz = 100000000, began = now(), made = began, phase = 0;
	unsigned noise = 1;
	size_t at = 0, sent = 0;
	int first = 0, count = 0, odd = 1, test = 0;
	unsigned char number = 0;
	for (;;) {
		struct pollfd p = {.fd = s, .events = POLLIN};
		if (poll(&p, 1, 1) > 0) {
			unsigned char c[5];
			ssize_t n = recv(s, c, sizeof c, MSG_WAITALL);
			if (n != sizeof c)
				return 0;
			uint32_t v = (uint32_t) c[1] << 24 | (uint32_t) c[2] << 16 | (uint32_t) c[3] << 8 | c[4];
			fprintf(stderr, "command(%d, %u)\n", c[0], v);
			if (c[0] == 1)
				hz = v;
			if (c[0] == 2)
				rate = v;
			if (c[0] == 7)
				test = strcmp(how, "untested") ? (int) v : 0;
		}
		if (!strcmp(how, "silent"))
			continue;
		if (!strcmp(how, "ends") && now() > began + 1)
			return 0;
		double turn = 2 * M_PI * (TONE_HZ - hz) / rate, until = now();
		int near = fabs(TONE_HZ - hz) < rate / 2;
		for (; made < until; made += 1 / rate, phase += turn) {
			unsigned char *to = queue[(first + count) % QUEUE].iq;
			noise = noise * 1103515245u + 12345u;
			to[at++] = (unsigned char) lrint(130 + (noise >> 16 & 255) / 128.0 - 1 + (near ? LEVEL * cos(phase) : 0));
			to[at++] = (unsigned char) lrint(126 + (noise >> 24 & 255) / 128.0 - 1 + (near ? LEVEL * sin(phase) : 0));
			if (test) {
				to[at - 2] = number++;
				to[at - 1] = number++;
			}
			if (at == BUNCH) {
				queue[(first + count) % QUEUE].due = made + late;
				at = 0;
				if (++count == QUEUE)
					return 1;
			}
		}
		phase = fmod(phase, 2 * M_PI);
		while (count && queue[first].due <= now()) {
			size_t n = BUNCH - sent;
			if (!strcmp(how, "slow"))
				n = n < 2500 ? n : 2500; /* Each millisecond and a bit. */
			if (!strcmp(how, "odd") && n > 1000)
				n = 777 + (size_t) (odd = (odd * 5 + 2) % 1000) * 2;
			ssize_t w = send(s, queue[first].iq + sent, n < BUNCH - sent ? n : BUNCH - sent, MSG_NOSIGNAL);
			if (w < 0)
				return 0;
			sent += (size_t) w;
			if (sent == BUNCH) {
				sent = 0;
				first = (first + 1) % QUEUE;
				count--;
			}
			if (!strcmp(how, "slow"))
				break;
		}
	}
}
