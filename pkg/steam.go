package cs2presence

import (
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"runtime"

	"github.com/andygrunwald/vdf"
)

type Steam struct {
	SteamPath string
}

func FindSteam() *Steam {
	var root string

	log.Printf("detected os: %s", runtime.GOOS)

	homedir, err := os.UserHomeDir()
	if err != nil {
		log.Panicf("couldn't find home dir? %w", err)
	}

	switch runtime.GOOS {
	case "windows":
		log.Fatalf("todo: windows is not yet supported")
	case "darwin":
		root = path.Join(homedir, "Library/Application Support/Steam")
	case "linux":
		root = path.Join(homedir, ".local/share/Steam")
	default:
		log.Fatalf("unknown os: %s", runtime.GOOS)
	}

	return &Steam{
		SteamPath: root,
	}
}

// finds the path of the steam library that contains the given appid
func (s *Steam) FindLibraryPathForApp(appId string) (string, error) {
	lib := path.Join(s.SteamPath, "steamapps/libraryfolders.vdf")

	f, err := os.Open(lib)
	if err != nil {
		return "", err
	}

	p := vdf.NewParser(f)
	m, err := p.Parse()
	if err != nil {
		return "", err
	}

	folders := m["libraryfolders"].(map[string]any)
	for _, entry := range folders {
		folder := entry.(map[string]any)
		apps := folder["apps"].(map[string]any)
		if apps[appId] != nil {
			return folder["path"].(string), nil
		}
		// for id := range apps {
		// 	if id == appId {
		// 		return nil, folder["path"].(string)
		// 	}
		// }
	}

	return "", errors.New("app not found")
}

func (s *Steam) FindSteamAppPath(appId string) (string, error) {
	libPath, err := s.FindLibraryPathForApp(appId)
	if err != nil {
		return "", err
	}

	manifestName := fmt.Sprintf("steamapps/appmanifest_%s.acf", appId)
	appManifest := path.Join(libPath, manifestName)

	f, err := os.Open(appManifest)
	if err != nil {
		return "", err
	}

	p := vdf.NewParser(f)
	m, err := p.Parse()
	if err != nil {
		return "", err
	}

	manifest := m["AppState"].(map[string]any)
	gameDirname := manifest["installdir"].(string)

	gameDir := path.Join(libPath, "steamapps/common", gameDirname)

	_, err = os.Stat(gameDir)
	if err != nil {
		return "", err
	}

	log.Printf("found game directory: %s", gameDir)

	return gameDir, nil
}
