package dashproc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"

	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

func BuildID(version string, page []byte) string {
	sum := sha256.Sum256(page)
	return version + "-" + hex.EncodeToString(sum[:constants.DASHBOARD_BUILD_HASH_BYTES])
}

func Load(path string) (types.DashboardState, bool, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return types.DashboardState{}, false, nil
		}
		return types.DashboardState{}, false, err
	}
	var st types.DashboardState
	if err := json.Unmarshal(b, &st); err != nil {
		return types.DashboardState{}, false, err
	}
	return st, true, nil
}

func Save(path string, st types.DashboardState) error {
	b, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return utils.WriteFileAtomic(path, b, 0o600, 0o700)
}

func SaveUnlessLive(path string, st types.DashboardState) error {
	old, ok, err := Load(path)
	if err == nil && ok && old.PID != st.PID && PidAlive(old.PID) {
		if birth, err := Birth(old.PID); err == nil && birth == old.Birth {
			return nil
		}
	}
	return Save(path, st)
}

func DropIfMine(path string, pid int) {
	st, ok, err := Load(path)
	if err != nil || !ok || st.PID != pid {
		return
	}
	_ = os.Remove(path)
}
