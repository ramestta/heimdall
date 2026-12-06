package processor

// checkpointBlockDiff checks ordering before subtraction, so a recovered
// child head cannot wrap uint64 and appear ready for a future checkpoint.
func checkpointBlockDiff(start, latest uint64) (uint64, error) {
	if latest < start || (start == 0 && latest == ^uint64(0)) {
		return 0, errChildBehindCheckpoint
	}
	return latest - start + 1, nil
}
