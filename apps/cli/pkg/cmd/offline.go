package cmd

import "github.com/urfave/cli/v2"

// OfflineMode wraps command execution for air-gapped environments.
func OfflineMode() cli.BeforeFunc {
	return func(c *cli.Context) error {
		if !c.Bool("offline") {
			return nil
		}

		// Disable external features
		c.Set("no-webhooks", "true")
		c.Set("no-elastic", "true")
		c.Set("skip-tools-check", "true")

		return nil
	}
}

// OfflineFlags returns flags for offline mode.
func OfflineFlags() []cli.Flag {
	return []cli.Flag{
		&cli.BoolFlag{
			Name:  "offline",
			Usage: "Run in air-gapped mode (no external network calls)",
		},
	}
}
