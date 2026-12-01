package jobs

// Harbor's own Job kinds and the pool each runs in.
func init() {
	kindPools["harbor_subtitle_timing"] = PoolHeavy // listens to the audio with ffmpeg
}
