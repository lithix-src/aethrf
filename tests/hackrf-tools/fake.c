/* Stands in for libhackrf under the real hackrf_info, hackrf_sweep and aetherrf-rx, so that
 * what those programs print can be tested without a radio. Loaded with LD_PRELOAD by
 * capture.sh and rx.sh. It never opens a device.
 *
 * FAKE says what goes wrong: ok, none, denied, busy, old, two, silent, unplug, hang. */
#include <libhackrf/hackrf.h>
#include <math.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#define BLOCKS 16
#define TONE_HZ 98500000.0

struct hackrf_device { int unused; };
static struct hackrf_device board;
static char *serials[] = {"00000000000000000123456789abcdef", "000000000000000000000000deadbeef"};
static hackrf_sample_block_cb_fn callback;
static uint16_t range[2];
static volatile int streaming;
static pthread_t feeder;

static int fake(const char *what) {
	const char *f = getenv("FAKE");
	return strcmp(f ? f : "ok", what) == 0;
}

int hackrf_init(void) { return HACKRF_SUCCESS; }
int hackrf_exit(void) { return HACKRF_SUCCESS; }

hackrf_device_list_t *hackrf_device_list(void) {
	static char *known[2];
	static hackrf_device_list_t list;
	list.devicecount = fake("none") ? 0 : fake("two") ? 2 : 1;
	list.serial_numbers = known;
	/* libhackrf reads the serial by opening the device, so a refusal hides it. */
	known[0] = fake("denied") ? NULL : serials[0];
	known[1] = serials[1];
	return &list;
}
void hackrf_device_list_free(hackrf_device_list_t *list) { (void) list; }
int hackrf_device_list_bus_sharing(hackrf_device_list_t *list, int i) { (void) list; (void) i; return 0; }

int hackrf_device_list_open(hackrf_device_list_t *list, int i, hackrf_device **device) {
	(void) list; (void) i;
	*device = &board;
	return fake("denied") || fake("busy") ? HACKRF_ERROR_LIBUSB : HACKRF_SUCCESS;
}
int hackrf_open_by_serial(const char *serial, hackrf_device **device) {
	*device = &board;
	if (fake("none") || fake("denied") || (serial && strcmp(serial, serials[0]) != 0))
		return HACKRF_ERROR_NOT_FOUND;
	return fake("busy") ? HACKRF_ERROR_LIBUSB : HACKRF_SUCCESS;
}
int hackrf_close(hackrf_device *d) { (void) d; streaming = 0; return HACKRF_SUCCESS; }

int hackrf_board_id_read(hackrf_device *d, uint8_t *v) { (void) d; *v = 2; return HACKRF_SUCCESS; }
int hackrf_board_rev_read(hackrf_device *d, uint8_t *v) { (void) d; *v = 0; return HACKRF_SUCCESS; }
int hackrf_version_string_read(hackrf_device *d, char *v, uint8_t n) {
	(void) d;
	strncpy(v, fake("old") ? "2018.01.1" : "2026.01.3", n);
	return HACKRF_SUCCESS;
}
int hackrf_usb_api_version_read(hackrf_device *d, uint16_t *v) {
	(void) d;
	*v = fake("old") ? 0x0102 : 0x0110;
	return HACKRF_SUCCESS;
}
int hackrf_board_partid_serialno_read(hackrf_device *d, read_partid_serialno_t *v) {
	(void) d; memset(v, 0, sizeof *v); return HACKRF_SUCCESS;
}
int hackrf_supported_platform_read(hackrf_device *d, uint32_t *v) {
	(void) d; *v = HACKRF_PLATFORM_HACKRF1_OG; return HACKRF_SUCCESS;
}
int hackrf_get_operacake_boards(hackrf_device *d, uint8_t *v) {
	(void) d; memset(v, HACKRF_OPERACAKE_ADDRESS_INVALID, 8); return HACKRF_SUCCESS;
}
int hackrf_read_selftest(hackrf_device *d, hackrf_selftest *t) { (void) d; memset(t, 0, sizeof *t); t->pass = true; return HACKRF_SUCCESS; }

int hackrf_set_sample_rate_manual(hackrf_device *d, uint32_t hz, uint32_t div) { (void) d; (void) hz; (void) div; return HACKRF_SUCCESS; }
int hackrf_set_baseband_filter_bandwidth(hackrf_device *d, uint32_t hz) { (void) d; (void) hz; return HACKRF_SUCCESS; }
int hackrf_set_vga_gain(hackrf_device *d, uint32_t v) { (void) d; (void) v; return HACKRF_SUCCESS; }
int hackrf_set_lna_gain(hackrf_device *d, uint32_t v) { (void) d; (void) v; return HACKRF_SUCCESS; }
int hackrf_set_amp_enable(hackrf_device *d, uint8_t v) { (void) d; (void) v; return HACKRF_SUCCESS; }
int hackrf_set_antenna_enable(hackrf_device *d, uint8_t v) { (void) d; (void) v; return HACKRF_SUCCESS; }

int hackrf_reset(hackrf_device *d) { (void) d; return HACKRF_SUCCESS; }

int hackrf_init_sweep(hackrf_device *d, const uint16_t *list, int ranges, uint32_t bytes, uint32_t step, uint32_t offset, enum sweep_style style) {
	(void) d; (void) ranges; (void) bytes; (void) step; (void) offset; (void) style;
	memcpy(range, list, sizeof range);
	return HACKRF_SUCCESS;
}

/* A quiet, noisy band with one carrier. The radio is tuned 7.5 MHz above each step. */
static void fill(uint8_t *block, uint64_t hz) {
	int8_t *iq = (int8_t *) block;
	double turn = 2 * M_PI * (TONE_HZ - ((double) hz + 7.5e6)) / 20e6;
	int hears = fabs(TONE_HZ - ((double) hz + 7.5e6)) < 1e7;
	for (int i = 5; i < BYTES_PER_BLOCK / 2; i++) {
		iq[2 * i] = (int8_t) (rand() % 5 - 2 + (hears ? 30 * cos(turn * i) : 0));
		iq[2 * i + 1] = (int8_t) (rand() % 5 - 2 + (hears ? 30 * sin(turn * i) : 0));
	}
	block[0] = block[1] = 0x7F;
	memcpy(block + 2, &hz, 8);
}

static void *feed(void *ctx) {
	(void) ctx;
	static uint8_t buffer[BLOCKS * BYTES_PER_BLOCK];
	int tunings = (range[1] - range[0]) / 20 * 2, next = 0;
	if (fake("silent")) return NULL;
	for (int transfers = 0; streaming; transfers++) {
		if (fake("unplug") && transfers == 3) { streaming = 0; return NULL; }
		for (int b = 0; b < BLOCKS; b++, next = (next + 1) % tunings)
			fill(buffer + b * BYTES_PER_BLOCK, (range[0] + next / 2 * 20 + next % 2 * 5) * 1000000ull);
		hackrf_transfer t = {.device = &board, .buffer = buffer, .buffer_length = sizeof buffer, .valid_length = sizeof buffer};
		callback(&t);
		usleep(6500);
	}
	return NULL;
}
int hackrf_start_rx_sweep(hackrf_device *d, hackrf_sample_block_cb_fn f, void *ctx) {
	(void) d; (void) ctx;
	callback = f;
	streaming = 1;
	while (fake("hang")) sleep(1);
	return pthread_create(&feeder, NULL, feed, NULL) ? HACKRF_ERROR_THREAD : HACKRF_SUCCESS;
}
int hackrf_is_streaming(hackrf_device *d) { (void) d; return streaming ? HACKRF_TRUE : HACKRF_ERROR_STREAMING_STOPPED; }

/* Everything below is for aetherrf-rx: 8 MS/s with a carrier 300 kHz above the center. Each
 * transfer starts with its number, so that a test sees what is missing. */
int hackrf_set_sample_rate(hackrf_device *d, const double hz) { (void) d; return hz == 8e6 || hz == 12e6 || hz == 20e6 ? HACKRF_SUCCESS : HACKRF_ERROR_INVALID_PARAM; }
int hackrf_set_freq(hackrf_device *d, const uint64_t hz) { (void) d; (void) hz; return HACKRF_SUCCESS; }

static void *feed_rx(void *ctx) {
	(void) ctx;
	static uint8_t buffer[262144];
	if (fake("silent")) return NULL;
	for (int i = 0; i < (int) sizeof buffer / 2; i++) {
		double angle = 2 * M_PI * 300e3 / 8e6 * i;
		((int8_t *) buffer)[2 * i] = (int8_t) (60 * cos(angle));
		((int8_t *) buffer)[2 * i + 1] = (int8_t) (60 * sin(angle));
	}
	for (int transfers = 0; streaming; transfers++) {
		if (fake("unplug") && transfers == 10) { streaming = 0; return NULL; }
		memcpy(buffer, &transfers, sizeof transfers);
		hackrf_transfer t = {.device = &board, .buffer = buffer, .buffer_length = sizeof buffer, .valid_length = sizeof buffer};
		callback(&t);
		usleep(fake("fast") ? 1000 : 16384);
	}
	return NULL;
}
int hackrf_start_rx(hackrf_device *d, hackrf_sample_block_cb_fn f, void *ctx) {
	(void) d; (void) ctx;
	callback = f;
	streaming = 1;
	return pthread_create(&feeder, NULL, feed_rx, NULL) ? HACKRF_ERROR_THREAD : HACKRF_SUCCESS;
}
int hackrf_stop_rx(hackrf_device *d) { (void) d; streaming = 0; pthread_join(feeder, NULL); return HACKRF_SUCCESS; }
int hackrf_get_m0_state(hackrf_device *d, hackrf_m0_state *v) {
	(void) d;
	memset(v, 0, sizeof *v);
	v->num_shortfalls = 3;
	return fake("old") ? HACKRF_ERROR_USB_API_VERSION : HACKRF_SUCCESS;
}
