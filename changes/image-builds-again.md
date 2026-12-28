# The container image builds again

## Fixed

- `task up` and `task update` stopped while they built the video program, with “x264 not found using pkg-config”. Ubuntu 26.04
  has the library x264 only in its shared form, so the image now brings that one, and the program uses it.

## Upgrading

- If an update stopped with that message, run it again. The station that ran before was not changed by it.

## Handoff

The build script was written for a file, `libx264.a`, that the package `libx264-dev` of Ubuntu 26.04 does not have. The note about
television said that the image had not been built. Now it was, from this change alone, on Linux x86-64 in Docker, without a radio:

- The whole image builds, 217 MB, and has no program that can transmit.
- `TestTheRealVideoTool` passes with the ffmpeg **of the image**, without network and with a read-only disk: interlaced MPEG-2 in two
  sizes becomes one H.264 video with sound.
- `task image:check` now also starts ffmpeg, so a missing library is found there.

The build went through the proxy of the test machine, with its certificate added for that run only.

### Not verified

- The image on ARM64, such as a Raspberry Pi, and on Rancher Desktop.
- Television with a radio.
