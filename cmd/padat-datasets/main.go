// Command padat-datasets generates isolated development and held-out fixtures.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	cryptorand "crypto/rand"
	"encoding/binary"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func makeFile(root, name string, f func(io.Writer) error) error {
	path := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return err
	}
	out, err := os.CreateTemp(filepath.Dir(path), ".fixture-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	err = f(out)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(out.Name(), path)
}

func writeFile(root, name string, data []byte) error {
	return makeFile(root, name, func(w io.Writer) error { _, err := w.Write(data); return err })
}

func sampleFiles(root string, seed uint64) error {
	const size = 384 << 10
	rng := rand.New(rand.NewPCG(seed, seed+1))
	repeated := bytes.Repeat([]byte{byte(37 + seed%255)}, size)
	structured := bytes.Repeat([]byte("<node t='alpha' status='ready'/>"), size/32)
	sequence := make([]byte, size)
	lanes := make([]byte, size)
	mixed := make([]byte, size)
	for i := range sequence {
		sequence[i] = byte(i*13 + int(seed))
		lanes[i] = byte(i/4*(1+i%4) + i%4*37)
		switch (i / 384) % 5 {
		case 0:
			mixed[i] = 100
		case 1:
			mixed[i] = byte(randValue(rng, 8) + 100)
		case 2:
			mixed[i] = lanes[i]
		case 3:
			mixed[i] = sequence[i]
		case 4:
			mixed[i] = byte(i % 11)
		}
	}
	sparse := bytes.Clone(structured)
	for i := int(seed%19) + 800; i < len(sparse); i += 919 {
		sparse[i] ^= 0x37
	}
	low := make([]byte, size)
	for i := range low {
		low[i] = byte(50 + randValue(rng, 5))
	}
	uniform := make([]byte, size)
	for i := range uniform {
		uniform[i] = byte(rng.Uint64())
	}
	random := make([]byte, size)
	if _, err := cryptorand.Read(random); err != nil {
		return err
	}
	block, err := aes.NewCipher([]byte("test-fixture-key"))
	if err != nil {
		return err
	}
	iv := make([]byte, aes.BlockSize)
	binary.LittleEndian.PutUint64(iv, seed)
	encrypted := make([]byte, len(structured))
	cipher.NewCTR(block, iv).XORKeyStream(encrypted, structured)
	var text, jsonData, csv, sql, log strings.Builder
	phrases := []string{
		"The harbor lights reflected across the water as the crew prepared to sail.",
		"Each morning the baker counted the trays and weighed the flour before dawn.",
		"A small archive of field notes records the birds observed along the estuary.",
		"We checked the western gate and continued down the path beside the orchard.",
		"The meeting ended shortly before the ferry reached the southern terminal.",
	}
	jsonData.WriteByte('[')
	csv.WriteString("id,route,station,status,value\n")
	sql.WriteString("CREATE TABLE observations (id INT, route VARCHAR(20), value INT);\n")
	for i := range 4200 {
		route, station, value := rng.IntN(35), rng.IntN(450), rng.IntN(20000)
		fmt.Fprintln(&text, phrases[(i+rng.IntN(3))%len(phrases)])
		if i > 0 {
			jsonData.WriteByte(',')
		}
		fmt.Fprintf(&jsonData, "\n{\"id\":%d,\"route\":\"north-%d\",\"station\":%d,\"status\":\"ok\",\"reading\":%d}", i, route, station, value)
		fmt.Fprintf(&csv, "%d,north-%d,%d,ok,%d\n", i, route, station, value)
		fmt.Fprintf(&sql, "INSERT INTO observations VALUES (%d,'north-%d',%d);\n", i, route, value)
		fmt.Fprintf(&log, "2026-11-12T%02d:%02d:%02dZ INFO route=north-%d station=%d reading=%d node=weather-%d\n", i/3600, i/60%60, i%60, route, station, value, i%14)
	}
	jsonData.WriteString("\n]\n")
	img := image.NewRGBA(image.Rect(0, 0, 448, 288))
	for y := 0; y < 288; y++ {
		for x := 0; x < 448; x++ {
			img.SetRGBA(x, y, color.RGBA{uint8(x/2 + y/4), uint8(x/4 + y/2), uint8((x / 16) * (y / 16)), 255})
		}
	}
	wav := make([]byte, 44, 44+88200*2)
	copy(wav, "RIFF")
	copy(wav[8:], "WAVEfmt ")
	binary.LittleEndian.PutUint32(wav[16:], 16)
	binary.LittleEndian.PutUint16(wav[20:], 1)
	binary.LittleEndian.PutUint16(wav[22:], 1)
	binary.LittleEndian.PutUint32(wav[24:], 44100)
	binary.LittleEndian.PutUint32(wav[28:], 88200)
	binary.LittleEndian.PutUint16(wav[32:], 2)
	binary.LittleEndian.PutUint16(wav[34:], 16)
	copy(wav[36:], "data")
	for i := range 88200 {
		t := float64(i) / 44100
		signal := math.Sin(2*math.Pi*440*t)*11000 + math.Sin(2*math.Pi*667*t)*2500
		wav = binary.LittleEndian.AppendUint16(wav, uint16(int16(signal)))
	}
	binary.LittleEndian.PutUint32(wav[4:], uint32(len(wav)-8))
	binary.LittleEndian.PutUint32(wav[40:], uint32(len(wav)-44))
	for _, file := range []struct {
		name string
		data []byte
	}{
		{"repeated.bin", repeated}, {"structured.bin", structured}, {"sequence.bin", sequence}, {"strided.bin", lanes},
		{"sparse.bin", sparse}, {"mixed.bin", mixed}, {"low-alphabet.bin", low}, {"pseudorandom.bin", uniform},
		{"crypto-random.bin", random}, {"encrypted.bin", encrypted}, {"text.txt", []byte(text.String())},
		{"data.json", []byte(jsonData.String())}, {"table.csv", []byte(csv.String())}, {"dump.sql", []byte(sql.String())},
		{"applications.log", []byte(log.String())}, {"pixels.rgba", img.Pix}, {"audio.wav", wav},
	} {
		if err := writeFile(root, file.name, file.data); err != nil {
			return err
		}
	}
	if err := makeFile(root, "image.png", func(w io.Writer) error { return png.Encode(w, img) }); err != nil {
		return err
	}
	if err := makeFile(root, "image.jpg", func(w io.Writer) error { return jpeg.Encode(w, img, &jpeg.Options{Quality: 86}) }); err != nil {
		return err
	}
	if err := makeFile(root, "archive.zip", func(w io.Writer) error {
		z := zip.NewWriter(w)
		f, err := z.Create("applications.log")
		if err != nil {
			return err
		}
		if _, err := io.WriteString(f, log.String()); err != nil {
			return err
		}
		return z.Close()
	}); err != nil {
		return err
	}
	if ffmpeg, err := exec.LookPath("ffmpeg"); err == nil {
		if err := makeFile(root, "video.mp4", func(w io.Writer) error {
			cmd := exec.Command(ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-threads", "1", "-f", "lavfi", "-i", "testsrc2=size=320x180:rate=24", "-t", "3", "-c:v", "mpeg4", "-threads", "1", "-movflags", "frag_keyframe+empty_moov", "-f", "mp4", "pipe:1")
			cmd.Stdout, cmd.Stderr = w, os.Stderr
			return cmd.Run()
		}); err != nil {
			return err
		}
	} else {
		fmt.Fprintln(os.Stderr, "Skipping generated MP4 because ffmpeg is unavailable")
	}
	return nil
}

func randValue(r *rand.Rand, n int) int { return r.IntN(n) }

func main() {
	root := flag.String("out", "datasets", "dataset directory")
	flag.Parse()
	for _, set := range []struct {
		name string
		seed uint64
	}{{"development", 19}, {"synthetic", 917}} {
		if err := sampleFiles(filepath.Join(*root, set.name), set.seed); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}
}
