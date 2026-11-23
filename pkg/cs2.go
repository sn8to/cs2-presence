package cs2presence

import (
	"errors"
	"log"
	"os"
	"path"
)

const GamestateConfigTemplate = `"CS2 Rich Presence v.1"
{
 "uri" "http://127.0.0.1:8182"
 "timeout" "5.0"
 "buffer"  "0.1"
 "throttle" "0.5"
 "heartbeat" "60.0"
 "auth"
 {
   "token" "TjMWgs6nNp1jpePD"
 }
 "output"
 {
   "precision_time" "3"
 }
 "data"
 {
   "provider"            "1"
   "map"                 "1"
   "round"               "1"
   "player_id"           "1"
   "player_state"        "1"
   "player_weapons"      "1"
   "player_match_stats"  "1"
 }
}`

func (s *Steam) EnsureCS2GamestateCfg() {
	gamePath, err := s.FindSteamAppPath("730")

	if err != nil {
		log.Fatalf("error getting cs2 game path: %s", err)
	}

	gamestatePath := path.Join(gamePath, "game/csgo/cfg/gamestate_integration_richpresence.cfg")

	_, err = os.Lstat(gamestatePath)

	if err == nil {
		log.Print("gamestate file already exists")
		return
	}

	if !errors.Is(err, os.ErrNotExist) {
		log.Fatalf("couldn't stat gamestate file: %s", err)
	}

	log.Print("need to make gamestate file")

	f, err := os.Create(gamestatePath)
	if err != nil {
		log.Fatalf("error creating gamestate file: %s", err)
	}

	_, err = f.WriteString(GamestateConfigTemplate)
	if err != nil {
		log.Fatalf("error writing to gamestate file: %s", err)
	}

	err = f.Close()
	if err != nil {
		log.Fatalf("error closing gamestate file: %s", err)
	}
}
