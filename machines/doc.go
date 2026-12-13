// Package machines reads ~/.obey/machines.yaml, the registry of ssh- and
// Tailscale-reachable machines shared by camp, obey and the Festival app.
//
// The schema is the frozen v1 contract written by camp
// (camp internal/machines). This package only reads it; camp remains the
// only writer.
package machines
