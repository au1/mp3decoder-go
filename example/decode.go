package main

import (
	"io"
	"log"
	"os"

	mp3decoder "gitlab.corp.mail.ru/moosic/backend/mp3decoder-go.git"
)

func main() {
	var err error

	var mp3File, pcmFile *os.File

	if mp3File, err = os.Open("in.mp3"); err != nil {
		log.Fatal(err)
	}

	decoderConfig := mp3decoder.NewDecoderConfig()
	decoderConfig.WantDecodedBuf = true

	dec := mp3decoder.NewDecoder(mp3File, decoderConfig)

	if pcmFile, err = os.Create("out.pcm"); err != nil {
		log.Fatal(err)
	}

	if _, err = io.Copy(pcmFile, dec); err != nil {
		log.Fatal(err)
	}

	log.Printf("bitrate %d, len: %d", dec.BitrateKbps, dec.ReaderDecodedSize)
}
