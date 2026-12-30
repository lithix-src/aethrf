/* An RTL-SDR on this computer, through the system's librtlsdr. */
#include "radio.h"

#include <rtl-sdr.h>

#include <stdio.h>
#include <string.h>
#include <unistd.h>

#define STALE 16384 /* Bytes thrown away after tuning, which may be older than that. */

static rtlsdr_dev_t *device;

/* Finds the radio with exactly this serial, and opens it. The library's own search is not used,
 * because it does not notice a second one. */
static int open_usb(const char *serial)
{
	char have[256] = "";
	int found = -1, same = 0, hidden = 0, count = (int) rtlsdr_get_device_count();
	for (int i = 0; i < count; i++) {
		if (rtlsdr_get_device_usb_strings((uint32_t) i, NULL, NULL, have)) {
			hidden++;
		} else if (!strcmp(have, serial)) {
			found = i;
			same++;
		}
	}
	if (same > 1) {
		fprintf(stderr, "open failed: %d radios have this serial\n", same);
		return 1;
	}
	if (same == 0) {
		fprintf(stderr, hidden ? "open failed: not allowed to ask a radio for its serial\n" : "open failed: no radio has this serial\n");
		return 1;
	}
	if (failed("rtlsdr_open()", rtlsdr_open(&device, (uint32_t) found)))
		return 1;
	/* One may have been unplugged since it was found, and then the numbers mean others. */
	if (rtlsdr_get_usb_strings(device, NULL, NULL, have) || strcmp(have, serial)) {
		fprintf(stderr, "open failed: no radio has this serial\n");
		return 1;
	}
	return 0;
}

static int prepare_usb(int gain, int bias)
{
	int steps[256];
	if (failed("rtlsdr_set_sample_rate()", rtlsdr_set_sample_rate(device, RATE_HZ)) ||
		failed("rtlsdr_set_agc_mode()", rtlsdr_set_agc_mode(device, 0)))
		return 1;
	int count = rtlsdr_get_tuner_gains(device, NULL);
	if (count < 1 || count > 256)
		return failed("rtlsdr_get_tuner_gains()", -1);
	rtlsdr_get_tuner_gains(device, steps);
	return failed("rtlsdr_set_tuner_gain_mode()", rtlsdr_set_tuner_gain_mode(device, 1)) ||
		failed("rtlsdr_set_tuner_gain()", rtlsdr_set_tuner_gain(device, closest(steps, count, gain))) ||
		failed("rtlsdr_set_bias_tee()", rtlsdr_set_bias_tee(device, bias));
}

static int tune_usb(uint32_t hz) { return failed("rtlsdr_set_center_freq()", rtlsdr_set_center_freq(device, hz)); }

static int begin_usb(void) { return failed("rtlsdr_reset_buffer()", rtlsdr_reset_buffer(device)); }

static int read_usb(unsigned char *iq, int bytes)
{
	static unsigned char stale[STALE];
	int got = 0;
	usleep(5000);
	if (failed("rtlsdr_read_sync()", rtlsdr_read_sync(device, stale, STALE, &got)) ||
		failed("rtlsdr_read_sync()", rtlsdr_read_sync(device, iq, bytes, &got)))
		return 1;
	if (got == bytes)
		return 0;
	fprintf(stderr, "Couldn't transfer any data: %d of %d bytes came\n", got, bytes);
	return 1;
}

static int stream_usb(void (*take)(unsigned char *from, uint32_t n, void *unused))
{
	int result = rtlsdr_read_async(device, take, NULL, 0, 1 << 16);
	return result < 0 ? result : -1; /* It ends by itself only if something is wrong. */
}

/* It only has an effect once reading has begun. */
static void cancel_usb(void) { rtlsdr_cancel_async(device); }

static void close_usb(void)
{
	if (!device)
		return;
	rtlsdr_set_bias_tee(device, 0); /* It would stay on for whoever comes next. */
	rtlsdr_close(device);
}

const struct radio usb_radio = {
	.open = open_usb, .prepare = prepare_usb, .tune = tune_usb, .begin = begin_usb, .read = read_usb,
	.stream = stream_usb, .cancel = cancel_usb, .close = close_usb, .silence_ms = 1000,
};
