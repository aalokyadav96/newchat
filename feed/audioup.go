package feed

import (
	"naevis/filemgr"
)

// -------------------- Audio Processing --------------------

func processAudio(savedPath, uploadDir, uniqueID string, entitytype filemgr.EntityType) ([]int, []string) {
	_ = entitytype
	resolutions, outputPath := processAudioResolutions(savedPath, uploadDir, uniqueID)
	var paths []string
	if outputPath != "" {
		paths = []string{normalizePath(outputPath)}
	}

	return resolutions, paths
}
