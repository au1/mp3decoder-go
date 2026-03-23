package mp3decoder

/*
#cgo CFLAGS: -g -O2
#define MINIMP3_IMPLEMENTATION
#define MAX_DECODE_FRAMES_COUNT 20

#include "minimp3.h"
#include <stdlib.h>
#include <stdio.h>

typedef struct {
    mp3dec_frame_info_t info;
    int frame_position;
    int frame_samples;
} mp3dec_frame_ext_t;



int decode(mp3dec_t *dec, unsigned char *data_buf, int data_buf_size, int max_decode_size, mp3dec_frame_ext_t *decoded_meta, int *decoded_meta_count, unsigned char *decoded_buf, int *decoded_buf_size) {
    int frame_samples, frame_position, pcm_size, data_decoded_size, frames_count;
    mp3d_sample_t pcm[MINIMP3_MAX_SAMPLES_PER_FRAME];
    mp3dec_frame_info_t frame_info;

    memset(&frame_info, 0, sizeof(frame_info));
    *decoded_buf_size = 0;
    *decoded_meta_count = 0;
    data_decoded_size = 0;
	frames_count = 0;

    do {
		frame_position = data_decoded_size;
        frame_samples = mp3dec_decode_frame(dec, data_buf, data_buf_size, pcm, &frame_info);

        if(frame_info.frame_bytes == 0) {
            break;
        }

        frame_position += frame_info.frame_offset;
        data_buf += frame_info.frame_bytes;
        data_buf_size -= frame_info.frame_bytes;
		max_decode_size -= frame_info.frame_bytes;
        data_decoded_size += frame_info.frame_bytes;

		if(frame_samples == 0) {
            continue;
        }

        if(decoded_meta != NULL) {
            memcpy(&(decoded_meta->info), &frame_info, sizeof(frame_info));
            decoded_meta->frame_position = frame_position;
            decoded_meta->frame_samples = frame_samples;
            decoded_meta ++;
           *decoded_meta_count += 1;
        }

        if(decoded_buf != NULL ) {
            pcm_size = frame_samples * frame_info.channels * sizeof(mp3d_sample_t);
            memcpy(decoded_buf, (unsigned char*)&(pcm), pcm_size);

            decoded_buf += pcm_size;
           *decoded_buf_size += pcm_size;
        }
    } while(data_buf_size > 0 && max_decode_size > 0 && MAX_DECODE_FRAMES_COUNT > ++frames_count);

    return data_decoded_size;
}
*/
import "C"
import (
	"io"
	"unsafe"
)

/*
  Из доки minimp3:
	  Short buffers may cause false sync and can produce 'squealing' artefacts.
	  The bigger the size of the input buffer, the more reliable the sync procedure.
	  We recommend having as many as 10 consecutive MP3 frames (~16KB) in the input buffer at a time.
*/

const maxSamplesPerFrame = 1152 * 2   //<max samples per frame> * <max channels per frame>
const minDecodeBufferSize = 16 * 1024 //минимальный размер буфера для декодирования
const maxDecodeFramesCount = 20       //максимальное количество фреймов которые можем задекодить

// DecodedMeta meta for decoded frame
type DecodedFrameMeta struct {
	FramePosition int
	FrameBytes    int
	FrameSamples  int

	Channels    int
	Hz          int
	Layer       int
	BitrateKbps int
}

//DecoderConfig config for Decoder
type DecoderConfig struct {
	WantDecodedBuf  bool
	WantDecodedMeta bool
}

// Decoder decode the mp3 stream by minimp3
type Decoder struct {
	reader io.Reader
	decode C.mp3dec_t
	config *DecoderConfig

	readerBuf   []byte
	decodedBuf  []byte
	decodedMeta []DecodedFrameMeta
	readerErr   error

	ReaderDecodedSize int
	Channels          int
	Hz                int
	Layer             int
	BitrateKbps       int
}

//NewDecoderConfig
func NewDecoderConfig() *DecoderConfig {
	return &DecoderConfig{
		WantDecodedBuf:  false,
		WantDecodedMeta: false,
	}
}

// NewDecoder
func NewDecoder(reader io.Reader, config *DecoderConfig) (decoder *Decoder) {
	decoder = &Decoder{
		reader: reader,
		decode: C.mp3dec_t{},
		config: config,
	}

	C.mp3dec_init(&decoder.decode)

	return
}

func (decoder *Decoder) readFrames() {
	if decoder.readerErr == nil {
		var readBuf = make([]byte, minDecodeBufferSize)
		nr, er := decoder.reader.Read(readBuf)

		if nr > 0 {
			decoder.readerBuf = append(decoder.readerBuf, readBuf[:nr]...)
		}

		decoder.readerErr = er
	}

	var readerBufSize, maxDecodeBufSize int

	readerBufSize = len(decoder.readerBuf)

	//Декодируем когда не пустой readerBuf и ошибка чтения, либо когда readerBuf больше 16Кбайт
	if decoder.readerErr != nil && readerBufSize > 0 {
		maxDecodeBufSize = readerBufSize
	} else if readerBufSize > minDecodeBufferSize {
		maxDecodeBufSize = readerBufSize - minDecodeBufferSize
	} else {
		return
	}

	var decodedMeta []C.mp3dec_frame_ext_t

	var decodedMetaPointer *C.mp3dec_frame_ext_t

	var decodedMetaCount int

	//Если нужна мета или если в decoder-е не установлены еще Channels/SampleRate/Bitrate/etc
	if decoder.config.WantDecodedMeta || decoder.Channels == 0 {
		decodedMeta = make([]C.mp3dec_frame_ext_t, maxDecodeFramesCount)
		decodedMetaPointer = (*C.mp3dec_frame_ext_t)(unsafe.Pointer(&decodedMeta[0]))
	}

	var decodedBuf []byte

	var decodedBufPointer *C.uchar

	var decodedBufSize int

	//Если нужен pcm буфер
	if decoder.config.WantDecodedBuf {
		decodedBuf = make([]byte, maxSamplesPerFrame*C.sizeof_mp3d_sample_t*maxDecodeFramesCount)
		decodedBufPointer = (*C.uchar)(unsafe.Pointer(&decodedBuf[0]))
	}

	readerDecodedSize := int(C.decode(&decoder.decode,
		(*C.uchar)(unsafe.Pointer(&decoder.readerBuf[0])), C.int(readerBufSize), C.int(maxDecodeBufSize),
		decodedMetaPointer, (*C.int)(unsafe.Pointer(&decodedMetaCount)),
		decodedBufPointer, (*C.int)(unsafe.Pointer(&decodedBufSize))))

	if decoder.config.WantDecodedMeta {
		meta := make([]DecodedFrameMeta, decodedMetaCount)

		for i := 0; i < decodedMetaCount; i++ {
			meta[i] = DecodedFrameMeta{
				FramePosition: decoder.ReaderDecodedSize + int(decodedMeta[i].frame_position),
				FrameBytes:    int(decodedMeta[i].info.frame_bytes - decodedMeta[i].info.frame_offset),
				FrameSamples:  int(decodedMeta[i].frame_samples),

				Channels:    int(decodedMeta[i].info.channels),
				Hz:          int(decodedMeta[i].info.hz),
				Layer:       int(decodedMeta[i].info.layer),
				BitrateKbps: int(decodedMeta[i].info.bitrate_kbps),
			}
		}

		decoder.decodedMeta = append(decoder.decodedMeta, meta...)
	}

	if decoder.config.WantDecodedBuf {
		decoder.decodedBuf = append(decoder.decodedBuf, decodedBuf[:decodedBufSize]...)
	}

	decoder.readerBuf = decoder.readerBuf[readerDecodedSize:]
	decoder.ReaderDecodedSize += readerDecodedSize

	if len(decodedMeta) != 0 && decoder.Channels == 0 {
		decoder.Channels = int(decodedMeta[0].info.channels)
		decoder.Hz = int(decodedMeta[0].info.hz)
		decoder.BitrateKbps = int(decodedMeta[0].info.bitrate_kbps)
		decoder.Layer = int(decodedMeta[0].info.layer)
	}
}

func (decoder *Decoder) GetFramesMetadata() (decodedMeta []DecodedFrameMeta, err error) {
	decoder.readFrames()
	decodedMeta = append(decodedMeta, decoder.decodedMeta...)
	decoder.decodedMeta = decoder.decodedMeta[:0]

	if len(decoder.readerBuf) == 0 {
		err = decoder.readerErr
	}

	return
}

func (decoder *Decoder) Read(buf []byte) (n int, err error) {
	if len(decoder.decodedBuf) == 0 {
		decoder.readFrames()
	}

	if len(decoder.decodedBuf) > 0 {
		n = copy(buf, decoder.decodedBuf[:])
		decoder.decodedBuf = decoder.decodedBuf[n:]
	}

	if len(decoder.readerBuf) == 0 && len(decoder.decodedBuf) == 0 {
		err = decoder.readerErr
	}

	return
}
