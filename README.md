# mp3decoder

MP3 decoder.
go binding for https://github.com/lieff/minimp3

Пример использования:

```
package main

import (
	"fmt"
	"io"
	"log"
	"os"

	"gitlab.corp.mail.ru/moosic/backend/mp3decoder-go.git"
)

func main() {
	var err error
	var file, pcmFile *os.File

	if file, err = os.Open("in.mp3"); err != nil {
		log.Fatal(err)
	}

	dec := mp3decoder.NewDecoder(file);

	if pcmFile, err = os.Create("out.pcm"); err != nil {
		log.Fatal(err)
	}

    if _, err = io.Copy(pcmFile, dec); err != nil {
		log.Fatal(err)
	}

	log.Printf("bitrate %d", dec.Brate)
}
```