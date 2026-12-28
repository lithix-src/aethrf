/* Stands in for librtlsdr under the real aetherrf-rtl, so that it can be tested without a radio.
 * Loaded with LD_PRELOAD by rtl.sh. It never opens a device.
 *
 * FAKE says what goes wrong: ok, none, twins, denied, claimed, silent, unplug, deaf. Calls that change the
 * radio go to standard error with FAKE_LOG. */
#include <rtl-sdr.h>

#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#define TONE_HZ 98500000.0
#define LEVEL 12.0 /* Of 127.5: about -20.5 dB. */

struct rtlsdr_dev { uint32_t index; };
static struct rtlsdr_dev radio;
static uint32_t center;
static double phase;
static volatile int streaming, canceled;
static int reads;
static unsigned noise = 1;

static int fake(const char *what)
{
	const char *f = getenv("FAKE");
	return strcmp(f ? f : "ok", what) == 0;
}

static int note(const char *call, long long value)
{
	if (getenv("FAKE_LOG"))
		fprintf(stderr, "%s(%lld)\n", call, value);
	return 0;
}

uint32_t rtlsdr_get_device_count(void) { return fake("none") ? 0 : 2; }
int rtlsdr_get_device_usb_strings(uint32_t i, char *m, char *p, char *serial)
{
	(void) m; (void) p;
	if (fake("denied"))
		return -3;
	/* The first one is what the library would take for "1". */
	strcpy(serial, fake("twins") || i == 1 ? "00000001" : "77");
	return 0;
}
int rtlsdr_open(rtlsdr_dev_t **d, uint32_t i)
{
	if (fake("claimed")) {
		fprintf(stderr, "\nKernel driver is active, or device is claimed by second instance of librtlsdr.\nusb_claim_interface error -6\n");
		return -6;
	}
	radio.index = i;
	*d = &radio;
	return 0;
}
int rtlsdr_get_usb_strings(rtlsdr_dev_t *d, char *m, char *p, char *serial) { return rtlsdr_get_device_usb_strings(d->index, m, p, serial); }
int rtlsdr_close(rtlsdr_dev_t *d) { (void) d; return note("close", 0); }
int rtlsdr_set_sample_rate(rtlsdr_dev_t *d, uint32_t v) { (void) d; return note("rate", v); }
int rtlsdr_set_agc_mode(rtlsdr_dev_t *d, int v) { (void) d; return note("agc", v); }
int rtlsdr_set_tuner_gain_mode(rtlsdr_dev_t *d, int v) { (void) d; return note("manual", v); }
int rtlsdr_set_tuner_gain(rtlsdr_dev_t *d, int v) { (void) d; return note("gain", v); }
int rtlsdr_set_bias_tee(rtlsdr_dev_t *d, int v) { (void) d; return note("bias", v); }
int rtlsdr_reset_buffer(rtlsdr_dev_t *d) { (void) d; return 0; }
int rtlsdr_get_tuner_gains(rtlsdr_dev_t *d, int *gains)
{
	static const int have[] = {0, 9, 14, 27, 37, 77, 87, 125, 144, 157, 166, 197, 207, 229, 254, 280, 297, 328, 338, 364, 372, 386, 402, 421, 434, 439, 445, 480, 496};
	(void) d;
	if (gains)
		memcpy(gains, have, sizeof have);
	return sizeof have / sizeof *have;
}
int rtlsdr_set_center_freq(rtlsdr_dev_t *d, uint32_t v)
{
	(void) d;
	center = v;
	if (fake("deaf"))
		fprintf(stderr, "[R82XX] PLL not locked!\n");
	return note("tune", v);
}

static void fill(unsigned char *to, int bytes)
{
	double turn = 2 * M_PI * (TONE_HZ - center) / 2400000;
	int near = fabs(TONE_HZ - center) < 1200000;
	for (int k = 0; k < bytes; k += 2, phase += turn) {
		noise = noise * 1103515245u + 12345u;
		double a = (noise >> 16 & 255) / 128.0 - 1, b = (noise >> 24 & 255) / 128.0 - 1;
		to[k] = (unsigned char) lrint(130 + a + (near ? LEVEL * cos(phase) : 0)); /* 130: a constant that is not a signal. */
		to[k + 1] = (unsigned char) lrint(126 + b + (near ? LEVEL * sin(phase) : 0));
	}
	phase = fmod(phase, 2 * M_PI);
}
int rtlsdr_read_sync(rtlsdr_dev_t *d, void *to, int bytes, int *got)
{
	(void) d;
	if (fake("unplug") && ++reads > 9)
		return -5;
	fill(to, bytes);
	*got = fake("silent") ? 0 : bytes;
	return 0;
}
int rtlsdr_read_async(rtlsdr_dev_t *d, rtlsdr_read_async_cb_t f, void *ctx, uint32_t n, uint32_t bytes)
{
	static unsigned char buf[1 << 16];
	(void) d; (void) n;
	streaming = 1;
	for (int k = 0; !canceled; k++) {
		if (fake("unplug") && k > 20)
			return -5;
		if (!fake("silent")) {
			fill(buf, (int) bytes);
			f(buf, bytes, ctx);
		}
		usleep(fake("fast") ? 100 : 13000);
	}
	return 0;
}
int rtlsdr_cancel_async(rtlsdr_dev_t *d) { (void) d; if (!streaming) return -2; canceled = 1; return 0; }
