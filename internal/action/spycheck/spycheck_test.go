package spycheck

import (
	"testing"

	"github.com/m-this/tf2-mvm-bots-go/internal/engine"
)

const (
	continued engine.Outcome = 1
	done      engine.Outcome = 2
)

/*
A suspect is held by client index from one tick to the next, and the server can
take the client away in between: on the Windows bed a bot joined RED, was the
teammate who was not there, and was kicked a moment later because RED was full.
The next tick read the weapon of a slot nobody held, and SourceMod threw
"Entity -1 (9) is invalid" from GetEntPropEnt.

The fake world below throws where SourceMod throws: IsPlayerAlive and the weapon
read both fail the test on a client who is not in the game.
*/
func TestUpdateOnlyFrisksASuspectWhoIsStillThere(t *testing.T) {
	const (
		actor   = 3
		suspect = 9
	)
	tests := []struct {
		name       string
		inGame     bool
		alive      bool
		firedAgo   float32
		want       engine.Outcome
		wantReason string
		wantHeld   int32
	}{
		{name: "left the game", inGame: false, want: continued, wantHeld: -1},
		{name: "dead", inGame: true, alive: false, want: continued, wantHeld: -1},
		{name: "alive and fighting", inGame: true, alive: true, firedAgo: 0.5, want: done, wantReason: "The suspect is fighting", wantHeld: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reason string
			defer engine.InstallActions(engine.ActionCalls{
				Continue: func() engine.Outcome { return continued },
				Done: func(r string) engine.Outcome {
					reason = r
					return done
				},
			})()
			defer engine.InstallSpy(engine.SpyCalls{
				GameTime: func() float32 { return 100.0 },
			})()
			defer engine.InstallBots(engine.BotCalls{
				NextBotOf:          func(int32) engine.Bot { return 1 },
				Vision:             func(engine.Bot) engine.Vision { return 1 },
				PrimaryKnownThreat: func(engine.Vision, bool) engine.Known { return 0 },
			})()
			inGame := func(client int32) bool {
				return client == actor || (client == suspect && tt.inGame)
			}
			defer engine.InstallSappers(engine.SapperCalls{
				IsValidClientIndex: func(client int32) bool { return client > 0 && client <= 64 && inGame(client) },
			})()
			defer engine.Install(engine.Calls{
				IsPlayerAlive: func(client int32) bool {
					if !inGame(client) {
						t.Fatalf("IsPlayerAlive(%d): Client %d is not in game", client, client)
					}
					return client == actor || tt.alive
				},
			})()
			defer engine.InstallSpyChecks(engine.SpyCheckCalls{
				TimeSinceWeaponFired: func(client int32) float32 {
					if !inGame(client) {
						t.Fatalf("TimeSinceWeaponFired(%d): Entity -1 (%d) is invalid", client, client)
					}
					return tt.firedAgo
				},
			})()

			checkEnd[actor] = 105.0
			nextLook[actor] = 101.0
			suspectOf[actor] = suspect

			if got := Update(actor); got != tt.want {
				t.Errorf("Update = %d, want %d", got, tt.want)
			}
			if reason != tt.wantReason {
				t.Errorf("reason = %q, want %q", reason, tt.wantReason)
			}
			if suspectOf[actor] != tt.wantHeld {
				t.Errorf("held suspect = %d, want %d", suspectOf[actor], tt.wantHeld)
			}
		})
	}
}
