package config

import (
	"fmt"

	"github.com/spf13/cobra"
)

type Config struct {
	Brokers []string
}

func New() (*Config, error) {
	cfg := &Config{}

	rootCmd, err := newRootCmd(cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create root command: %w", err)
	}

	if err = rootCmd.Execute(); err != nil {
		return nil, fmt.Errorf("failed to execute root command: %w", err)
	}
	return cfg, nil
}

func newRootCmd(cfg *Config) (*cobra.Command, error) {
	cmd := &cobra.Command{
		Use:   "gophnadzor",
		Short: "goph-nadzor message interceptor",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println("broker servers:", cfg.Brokers)
		},
	}

	cmd.Flags().StringSliceVarP(
		&cfg.Brokers,
		"brokers",
		"b",
		[]string{"localhost:9092"},
		"kafka brokers")

	if err := cmd.MarkFlagRequired("brokers"); err != nil {
		return nil, fmt.Errorf("failed to mark brokers flag as required: %w", err)
	}

	return cmd, nil
}
