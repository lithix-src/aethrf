#!/bin/sh
# Builds a small FFmpeg out of the source in the current directory, for television only. The
# container image has this one, and not the package of Ubuntu, for two reasons: the package brings
# about 400 MB with it, and this one can read nothing but its standard input and three formats, so
# what a stranger sends over the air meets far less code.
#
#   sh build.sh PROGRAM      Needs gcc, make, nasm, pkg-config and libx264-dev.
#
# With x264 in it, the program is under the GPL, version 2 or later. AetherRF only starts it.
set -eu
to=${1:?usage: build.sh PROGRAM}
# x264 goes into the program, so that the image does not depend on the name of its package.
mkdir -p static
sed 's/-lx264/-l:libx264.a -lpthread -lm/; s/-DX264_API_IMPORTS//' "$(pkg-config --variable=libdir x264)/pkgconfig/x264.pc" >static/x264.pc
PKG_CONFIG_PATH=$PWD/static ./configure --disable-everything --disable-autodetect --disable-doc --disable-debug --disable-network \
	--disable-ffplay --disable-ffprobe --disable-avdevice --enable-gpl --enable-libx264 \
	--enable-protocol=pipe \
	--enable-demuxer=mpegts --enable-parser=mpegvideo,h264,ac3 --enable-decoder=mpeg2video,h264,ac3 \
	--enable-filter=yadif,scale,setsar,pad,aresample,aformat,anull,null,format,fps \
	--enable-encoder=libx264,aac --enable-muxer=mp4 --enable-bsf=aac_adtstoasc,extract_extradata,h264_mp4toannexb
make -j"$(nproc)" ffmpeg
strip -o "$to" ffmpeg
