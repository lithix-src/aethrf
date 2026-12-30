/* What aetherrf-rtl needs of a radio: one on USB (usb.c), or one that rtl_tcp offers on another
 * computer (net.c). There is nothing here that transmits. */
#ifndef AETHERRF_RADIO_H
#define AETHERRF_RADIO_H

#include <signal.h>
#include <stdint.h>

#define RATE_HZ 2400000
#define MHZ 1000000LL

struct radio {
	int (*open)(const char *where);
	/* Sets the rate, the step of the tuner closest to gain, and the supply for an antenna amplifier. */
	int (*prepare)(int gain, int bias);
	int (*tune)(uint32_t hz);
	int (*begin)(void); /* Once, before anything is read. */
	/* Fills iq with samples that were received after tuning, for scans. */
	int (*read)(unsigned char *iq, int bytes);
	/* Passes samples on until it is canceled or something fails, which is then its result. */
	int (*stream)(void (*take)(unsigned char *from, uint32_t n, void *unused));
	void (*cancel)(void); /* Repeated until stream has returned. */
	void (*close)(void);
	int silence_ms; /* This long without data is a failure. */
};

extern const struct radio usb_radio, net_radio;
extern volatile sig_atomic_t stop;

/* Says what failed if result is negative, and returns whether it is. */
int failed(const char *what, int result);

/* The step that is closest to wanted. It is said, because the station records it. */
int closest(const int *steps, int count, int wanted);

long long now_ms(void);

#endif
