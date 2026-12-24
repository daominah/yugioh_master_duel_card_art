package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"time"
)

// this program makes a video that shows the difference between OCG and TCG arts:
// each pair of images blinks between the two arts, so the changed part flickers.
// Pairs are sorted by card ID descending (newest card first), OCG is shown before TCG.

// Inputs (edit for each run):
const (
	// inputDir directly contains the image pairs, named
	// "{name}_{cardID}[_alt{altID}]_{ocg|tcg}.png" (by cmd/rename_from_extracted)
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_21489_23170\upscayl_png_remacri-4x_4x`
	inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_19377_21464\upscayl_png_upscayl-standard-4x_4x`
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_17614_19210\upscayl_png_remacri-4x_4x`
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_16392_17474\upscayl_png_remacri-4x_4x`
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_15054_16280\upscayl_png_upscayl-standard-4x_4x`
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_14406_15053\upscayl_png_remacri-4x_4x`
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_13727_14360\upscayl_png_upscayl-standard-4x_4x`
	// inputDir = `D:\tmp_process_MD_file\MD_different_censored_up2048\r_12750_13643\upscayl_png_remacri-4x_4x`

	// ffmpegPath can be just "ffmpeg" if it is in PATH
	ffmpegPath = `D:\opt\ffmpeg\bin\ffmpeg.exe`

	// pairDuration is how long a pair stays on screen
	pairDuration = 4500 * time.Millisecond

	// blinksPerPair is how many times each art of a pair is shown,
	// so one image lasts pairDuration / (2 * blinksPerPair)
	blinksPerPair = 3

	// videoFrameRate is frames per second of the video, each image is repeated to fill it.
	// Common values, with image durations that are a whole number of frames:
	//   - 24: 0.125, 0.25, 0.5, 0.75, 1 second
	//   - 30: 0.1, 0.2, 0.5, 0.7, 1 second
	//   - 60: 0.1, 0.25, 0.5, 0.7, 0.75, 1 second
	// Other durations still work: images alternate between 2 durations
	// that differ by 1 frame, the total is still right.
	videoFrameRate = 60

	// videoSize is the width and height of the video in pixels, must be even.
	// An image that is not square is fitted inside, with black bars.
	videoSize = 2048

	// videoQuality is how much detail the video may lose to save space (x264 "crf"),
	// from 0 (no loss, huge file) to 51 (worst, tiny file).
	// A smaller number means a sharper picture and a larger file.
	// At 18 the loss is already hard to see, 12 is extra safe.
	videoQuality = 12
)

// outputPath is overwritten if it exists.
// The default is next to the range directory: "...\r_21489_23170.mp4"
var outputPath = filepath.Dir(inputDir) + ".mp4"

func main() {
	log.SetFlags(log.Lshortfile | log.Ltime)
	beginT := time.Now()

	if pairDuration <= 0 || blinksPerPair <= 0 || videoFrameRate <= 0 {
		log.Fatalf("error pairDuration, blinksPerPair and videoFrameRate must be positive")
	}
	pairs, err := readPairs(inputDir)
	if err != nil {
		log.Fatalf("error readPairs: %v", err)
	}
	log.Printf("found %v pairs in %v", len(pairs), inputDir)
	log.Printf("duration per image: %v, per pair: %v, total video: %v",
		pairDuration/(2*blinksPerPair), pairDuration, time.Duration(len(pairs))*pairDuration)
	framesPerImage := pairDuration.Seconds() * videoFrameRate / (2 * blinksPerPair)
	log.Printf("frames per image: %.4g, at %v frames per second", framesPerImage, videoFrameRate)
	if framesPerImage < 1 {
		log.Fatalf("error an image is shorter than 1 frame, increase videoFrameRate or pairDuration")
	}

	if err := makeVideo(pairs, outputPath); err != nil {
		log.Fatalf("error makeVideo: %v", err)
	}
	outputInfo, err := os.Stat(outputPath)
	if err != nil {
		log.Fatalf("error os.Stat: %v", err)
	}
	log.Printf("created %v, file size: %.1f MB, run duration: %v",
		outputPath, float64(outputInfo.Size())/1e6, time.Since(beginT))
}

// readPairs returns the pairs in the order they are shown in the video.
// It returns an error if any image has no counterpart,
// because skipping it silently would hide a missing upscaled image.
func readPairs(dir string) ([]imagePair, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("error os.ReadDir: %w", err)
	}
	pairByName := make(map[string]*imagePair)
	for _, f := range files {
		match := regexpImageName.FindStringSubmatch(f.Name())
		if f.IsDir() || match == nil {
			log.Printf("ignored %v", f.Name())
			continue
		}
		name, region := match[1], match[4]
		pair, isFound := pairByName[name]
		if !isFound {
			pair = &imagePair{name: name}
			pair.cardID, err = strconv.Atoi(match[2])
			if err != nil {
				return nil, fmt.Errorf("error strconv.Atoi cardID of %v: %w", f.Name(), err)
			}
			if match[3] != "" {
				pair.altID, err = strconv.Atoi(match[3])
				if err != nil {
					return nil, fmt.Errorf("error strconv.Atoi altID of %v: %w", f.Name(), err)
				}
			}
			pairByName[name] = pair
		}
		if region == "ocg" {
			pair.ocgPath = filepath.Join(dir, f.Name())
		} else {
			pair.tcgPath = filepath.Join(dir, f.Name())
		}
	}

	var pairs []imagePair
	for _, pair := range pairByName {
		if pair.ocgPath == "" || pair.tcgPath == "" {
			return nil, fmt.Errorf("missing OCG or TCG image of %v", pair.name)
		}
		pairs = append(pairs, *pair)
	}
	if len(pairs) == 0 {
		return nil, fmt.Errorf("no image pairs in %v", dir)
	}
	sort.Slice(pairs, func(i, j int) bool {
		a, b := pairs[i], pairs[j]
		if a.cardID != b.cardID {
			return a.cardID > b.cardID
		}
		if a.altID != b.altID {
			return a.altID > b.altID
		}
		return a.name < b.name
	})
	return pairs, nil
}

// makeVideo pipes the images to ffmpeg as a low frame rate input, one image is one frame,
// then ffmpeg repeats them to reach videoFrameRate.
func makeVideo(pairs []imagePair, outputPath string) error {
	// a fraction instead of a decimal, so there is no rounding for a duration like 3 seconds
	inputFrameRate := fmt.Sprintf("%d/%d", 2*blinksPerPair*int64(time.Second), int64(pairDuration))
	filter := fmt.Sprintf("scale=%[1]d:%[1]d:force_original_aspect_ratio=decrease:flags=lanczos"+
		":out_color_matrix=bt709:out_range=tv,"+
		"pad=%[1]d:%[1]d:(ow-iw)/2:(oh-ih)/2,setsar=1,format=yuv420p", videoSize)
	cmd := exec.Command(ffmpegPath,
		"-hide_banner", "-loglevel", "warning", "-y",
		"-f", "image2pipe", "-framerate", inputFrameRate, "-c:v", "png", "-i", "-",
		"-vf", filter,
		// repeats frames here instead of by an "fps" filter: ffmpeg restarts the filters
		// when the image size changes (square to tall art), which drops an image
		"-fps_mode", "cfr", "-r", strconv.Itoa(videoFrameRate),
		"-c:v", "libx264", "-crf", strconv.Itoa(videoQuality), "-preset", "medium",
		"-colorspace", "bt709", "-color_primaries", "bt709",
		"-movflags", "+faststart", // allows playing on web before fully downloaded
		outputPath)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return fmt.Errorf("error cmd.StdinPipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("error cmd.Start ffmpeg, check ffmpegPath: %w", err)
	}
	writeErr := writeFrames(stdin, pairs)
	_ = stdin.Close() // tells ffmpeg there are no more images
	// if ffmpeg failed, writeErr is only a broken pipe, the cause is in its log
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("error cmd.Wait ffmpeg: %w, writeFrames: %v", err, writeErr)
	}
	if writeErr != nil {
		return fmt.Errorf("error writeFrames: %w", writeErr)
	}
	return nil
}

func writeFrames(w io.Writer, pairs []imagePair) error {
	for i, pair := range pairs {
		log.Printf("doing %v/%v: %v", i+1, len(pairs), pair.name)
		ocg, err := os.ReadFile(pair.ocgPath)
		if err != nil {
			return fmt.Errorf("error os.ReadFile: %w", err)
		}
		tcg, err := os.ReadFile(pair.tcgPath)
		if err != nil {
			return fmt.Errorf("error os.ReadFile: %w", err)
		}
		for range blinksPerPair {
			for _, image := range [][]byte{ocg, tcg} {
				if _, err := w.Write(image); err != nil {
					return fmt.Errorf("error w.Write %v: %w", pair.name, err)
				}
			}
		}
	}
	return nil
}

// regexpImageName captures: name without region, cardID, altID (can be empty), region
var regexpImageName = regexp.MustCompile(`^(.+_(\d+)(?:_alt(\d+))?)_(ocg|tcg)\.png$`)

// imagePair is the OCG and TCG arts of the same card
type imagePair struct {
	name    string // file name without region, example: "black_chaos_22950"
	cardID  int
	altID   int // 0 if this is not an alternative art
	ocgPath string
	tcgPath string
}
