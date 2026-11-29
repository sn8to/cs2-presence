package main

import (
	"encoding/json/v2"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/altfoxie/drpc"
	cs2 "github.com/sn8to/cs2-presence/pkg"
)

var client *drpc.Client

var presenceStart time.Time = time.Now()
var currentMatchStart time.Time = time.Time{}

type GamestateRequest struct {
	Provider struct {
		Name      string `json:"name"`
		AppId     int    `json:"appid"`
		Version   int    `json:"version"`
		SteamId   string `json:"steamid"`
		Timestamp int    `json:"timestamp"`
	} `json:"provider"`
	Auth struct {
		Token string `json:"token"`
	} `json:"auth"`
	Player struct {
		SteamId      string `json:"steamid"`
		Name         string `json:"name"`
		Clan         string `json:"clan"`
		ObserverSlot int    `json:"observer_slot"`
		Team         string `json:"team"`
		Activity     string `json:"activity"`
		State        struct {
			Health          int  `json:"health"`
			HealthC4Preview int  `json:"health_c4_preview"`
			Armor           int  `json:"armor"`
			Helmet          bool `json:"helmet"`
			DefuseKit       bool `json:"defusekit"`
			Flashed         int  `json:"flashed"`
			Smoked          int  `json:"smoked"`
			Burning         int  `json:"burning"`
			Money           int  `json:"money"`
			RoundKills      int  `json:"round_kills"`
			RoundKillHS     int  `json:"round_killhs"`
			EquipValue      int  `json:"equip_value"`
		} `json:"state"`
		Weapons map[string]struct {
			Name        string `json:"name"`
			PaintKit    string `json:"paintkit"`
			Type        string `json:"type"`
			State       string `json:"state"`
			AmmoClip    int    `json:"ammo_clip"`
			AmmoClipMax int    `json:"ammo_clip_max"`
			AmmoReserve int    `json:"ammo_reserve"`
		} `json:"weapons"`
		MatchStats struct {
			Kills   int `json:"kills"`
			Assists int `json:"assists"`
			Deaths  int `json:"deaths"`
			MVPs    int `json:"mvps"`
			Score   int `json:"score"`
		} `json:"match_stats"`
	} `json:"player"`
	Map struct {
		Mode   string `json:"mode"`
		Name   string `json:"name"`
		Phase  string `json:"phase"`
		Round  int    `json:"round"`
		TeamCT struct {
			Score                  int `json:"score"`
			ConsecutiveRoundLosses int `json:"consecutive_round_losses"`
			TimeoutsRemaining      int `json:"timeouts_remaining"`
			MatchesWonThisSeries   int `json:"matches_won_this_series"`
		} `json:"team_ct"`
		TeamT struct {
			Score                  int `json:"score"`
			ConsecutiveRoundLosses int `json:"consecutive_round_losses"`
			TimeoutsRemaining      int `json:"timeouts_remaining"`
			MatchesWonThisSeries   int `json:"matches_won_this_series"`
		} `json:"team_t"`
		NumMatchesToWinSeries int `json:"num_matches_to_win_series"`
	} `json:"map"`
	Round struct {
		Phase string `json:"phase"`
		Bomb  string `json:"bomb"`
	} `json:"round"`

	Extra map[string]any `json:",embed"`
}

var GamemodeNames = map[string]string{
	"competitive":        "Competitive",
	"wingman":            "Wingman",
	"rush":               "Rush",
	"casual":             "Casual",
	"deathmatch":         "Deathmatch",
	"gungameprogressive": "Arms Race",
	"retakes":            "Retakes",
	"custom":             "a Custom Game",
}

func GetActiveWeapon(s GamestateRequest) string {
	for _, weapon := range s.Player.Weapons {
		if weapon.State == "active" {
			return weapon.Name
		}
	}
	return ""
}

func GetMatchScore(s GamestateRequest) string {
	return fmt.Sprintf("%d : %d", s.Map.TeamCT.Score, s.Map.TeamT.Score)
}

func HandleGamestate(w http.ResponseWriter, r *http.Request) {
	log.Printf("handling gamestate update")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("invalid request body: %v", err)
		return
	}

	var s GamestateRequest

	if err := json.Unmarshal(body, &s); err != nil {
		log.Printf("invalid request body: %v", err)
		return
	}

	if s.Map.Name != "" {
		if currentMatchStart.IsZero() {
			currentMatchStart = time.Now()
			log.Printf("detected new match start, time: %s", currentMatchStart)
		}
		switch s.Map.Mode {
		case "gungameprogressive", "deathmatch":
			if s.Provider.SteamId != s.Player.SteamId {
				client.SetActivity(drpc.Activity{
					Details: fmt.Sprintf("Spectating %s", GamemodeNames[s.Map.Mode]),
					State:   fmt.Sprintf("%dHP / %s", s.Player.State.Health, GetActiveWeapon(s)),
					Assets: &drpc.Assets{
						LargeImage: fmt.Sprintf("https://raw.githubusercontent.com/MurkyYT/cs2-map-icons/main/images/thumbs/%s_1_png.png", s.Map.Name),
						LargeText:  s.Map.Name,
						SmallImage: fmt.Sprintf("https://wsrv.nl/?url=https://raw.githubusercontent.com/Juknum/counter-strike-icons/refs/heads/main/cs2/panorama/images/icons/%s_logo.svg&output=png", strings.ToLower(s.Player.Team)),
						SmallText:  fmt.Sprintf("Playing %s", s.Player.Team),
					},
					Timestamps: &drpc.Timestamps{
						Start: currentMatchStart,
					},
				})
				break
			}
			client.SetActivity(drpc.Activity{
				Details: fmt.Sprintf("Playing %s", GamemodeNames[s.Map.Mode]),
				State:   fmt.Sprintf("%dHP / %s", s.Player.State.Health, GetActiveWeapon(s)),
				Assets: &drpc.Assets{
					LargeImage: fmt.Sprintf("https://raw.githubusercontent.com/MurkyYT/cs2-map-icons/main/images/thumbs/%s_1_png.png", s.Map.Name),
					LargeText:  s.Map.Name,
					SmallImage: fmt.Sprintf("https://wsrv.nl/?url=https://raw.githubusercontent.com/Juknum/counter-strike-icons/refs/heads/main/cs2/panorama/images/icons/%s_logo.svg&output=png", strings.ToLower(s.Player.Team)),
					SmallText:  fmt.Sprintf("Playing %s", s.Player.Team),
				},
				Timestamps: &drpc.Timestamps{
					Start: currentMatchStart,
				},
			})
		default:
			if s.Provider.SteamId != s.Player.SteamId {
				client.SetActivity(drpc.Activity{
					Details: fmt.Sprintf("Spectating %s [ %s ]", GamemodeNames[s.Map.Mode], GetMatchScore(s)),
					State:   fmt.Sprintf("%dHP / %s", s.Player.State.Health, GetActiveWeapon(s)),
					Assets: &drpc.Assets{
						LargeImage: fmt.Sprintf("https://raw.githubusercontent.com/MurkyYT/cs2-map-icons/main/images/thumbs/%s_1_png.png", s.Map.Name),
						LargeText:  s.Map.Name,
						SmallImage: fmt.Sprintf("https://wsrv.nl/?url=https://raw.githubusercontent.com/Juknum/counter-strike-icons/refs/heads/main/cs2/panorama/images/icons/%s_logo.svg&output=png", strings.ToLower(s.Player.Team)),
						SmallText:  fmt.Sprintf("Playing %s", s.Player.Team),
					},
					Timestamps: &drpc.Timestamps{
						Start: currentMatchStart,
					},
				})
				break
			}
			client.SetActivity(drpc.Activity{
				Details: fmt.Sprintf("Playing %s [ %s ]", GamemodeNames[s.Map.Mode], GetMatchScore(s)),
				State:   fmt.Sprintf("%dHP / $%d", s.Player.State.Health, s.Player.State.Money),
				Assets: &drpc.Assets{
					LargeImage: fmt.Sprintf("https://raw.githubusercontent.com/MurkyYT/cs2-map-icons/main/images/thumbs/%s_1_png.png", s.Map.Name),
					LargeText:  s.Map.Name,
					SmallImage: fmt.Sprintf("https://wsrv.nl/?url=https://raw.githubusercontent.com/Juknum/counter-strike-icons/refs/heads/main/cs2/panorama/images/icons/%s_logo.svg&output=png", strings.ToLower(s.Player.Team)),
					SmallText:  fmt.Sprintf("Playing %s", s.Player.Team),
				},
				Timestamps: &drpc.Timestamps{
					Start: currentMatchStart,
				},
			})
		}
	} else if s.Player.Activity == "menu" {
		if !currentMatchStart.IsZero() {
			currentMatchStart = time.Time{}
			log.Printf("match end, resetting timer")
		}
		client.SetActivity(drpc.Activity{
			Details: "In Menu",
			Timestamps: &drpc.Timestamps{
				Start: presenceStart,
			},
		})
	} else {
		log.Printf("** unhandled activity update")
	}

	// log.Printf("raw request body: %s", body)
}

func CreateGamestate() {
	s := cs2.FindSteam()
	s.EnsureCS2GamestateCfg()

	log.Printf("gamestate created")
}

func main() {
	mux := http.NewServeMux()
	client = drpc.New("1158877933042143272")

	CreateGamestate()

	mux.HandleFunc("/", HandleGamestate)

	http.ListenAndServe(":8182", mux)
}
