package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
	"github.com/timholm/repo-validator/internal/api"
	"github.com/timholm/repo-validator/internal/config"
	"github.com/timholm/repo-validator/internal/db"
	"github.com/timholm/repo-validator/internal/validator"
)

func main() {
	cfg := config.Load()

	root := &cobra.Command{
		Use:   "repo-validator",
		Short: "Post-ship quality validator for claude-code-factory repos",
	}

	validateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate a single repo",
		RunE: func(cmd *cobra.Command, args []string) error {
			repo, _ := cmd.Flags().GetString("repo")
			if repo == "" {
				return fmt.Errorf("--repo is required")
			}
			ctx := context.Background()
			v := validator.New(cfg)
			result, err := v.Validate(ctx, repo)
			if err != nil {
				return fmt.Errorf("validation failed: %w", err)
			}
			printResult(result)
			if cfg.PostgresURL != "" {
				store, err := db.New(cfg.PostgresURL)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: could not connect to db: %v\n", err)
					return nil
				}
				defer store.Close()
				if err := store.SaveScore(ctx, result.Repo, result.Score, result.DetailsJSON(), result.ValidatedAt); err != nil {
					fmt.Fprintf(os.Stderr, "warning: could not save score: %v\n", err)
				}
			}
			if result.Score < cfg.MinScore {
				os.Exit(1)
			}
			return nil
		},
	}
	validateCmd.Flags().String("repo", "", "GitHub repo in owner/name format")

	validateAllCmd := &cobra.Command{
		Use:   "validate-all",
		Short: "Validate all repos for the configured GitHub user",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := context.Background()
			v := validator.New(cfg)
			repos, err := v.ListRepos(ctx)
			if err != nil {
				return fmt.Errorf("listing repos: %w", err)
			}
			var store *db.Store
			if cfg.PostgresURL != "" {
				store, err = db.New(cfg.PostgresURL)
				if err != nil {
					fmt.Fprintf(os.Stderr, "warning: could not connect to db: %v\n", err)
				} else {
					defer store.Close()
				}
			}
			var failed int
			for _, repo := range repos {
				result, err := v.Validate(ctx, repo)
				if err != nil {
					fmt.Fprintf(os.Stderr, "error validating %s: %v\n", repo, err)
					failed++
					continue
				}
				printResult(result)
				if store != nil {
					if err := store.SaveScore(ctx, result.Repo, result.Score, result.DetailsJSON(), result.ValidatedAt); err != nil {
						fmt.Fprintf(os.Stderr, "warning: could not save score for %s: %v\n", repo, err)
					}
				}
				if result.Score < cfg.MinScore {
					failed++
				}
			}
			if failed > 0 {
				return fmt.Errorf("%d repos below minimum score of %d", failed, cfg.MinScore)
			}
			return nil
		},
	}

	scoresCmd := &cobra.Command{
		Use:   "scores",
		Short: "Show latest scores from the database",
		RunE: func(cmd *cobra.Command, args []string) error {
			if cfg.PostgresURL == "" {
				return fmt.Errorf("POSTGRES_URL is required for scores command")
			}
			store, err := db.New(cfg.PostgresURL)
			if err != nil {
				return fmt.Errorf("connecting to db: %w", err)
			}
			defer store.Close()
			scores, err := store.ListScores(context.Background())
			if err != nil {
				return fmt.Errorf("listing scores: %w", err)
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "REPO\tSCORE\tVALIDATED")
			for _, s := range scores {
				fmt.Fprintf(w, "%s\t%d\t%s\n", s.Name, s.Score, s.ValidatedAt.Format("2006-01-02 15:04"))
			}
			w.Flush()
			return nil
		},
	}

	pruneCmd := &cobra.Command{
		Use:   "prune",
		Short: "Archive or delete repos below the minimum score",
		RunE: func(cmd *cobra.Command, args []string) error {
			dryRun, _ := cmd.Flags().GetBool("dry-run")
			deleteMode, _ := cmd.Flags().GetBool("delete")
			ctx := context.Background()

			if cfg.PostgresURL == "" {
				return fmt.Errorf("POSTGRES_URL is required for prune command")
			}
			store, err := db.New(cfg.PostgresURL)
			if err != nil {
				return fmt.Errorf("connecting to db: %w", err)
			}
			defer store.Close()

			p := validator.NewPruner(cfg)
			scores, err := store.ListScores(ctx)
			if err != nil {
				return fmt.Errorf("listing scores: %w", err)
			}
			var targets []string
			for _, s := range scores {
				if s.Score < cfg.MinScore {
					targets = append(targets, s.Name)
				}
			}
			if len(targets) == 0 {
				fmt.Println("No repos below minimum score. Nothing to prune.")
				return nil
			}
			for _, repo := range targets {
				if dryRun {
					fmt.Printf("[dry-run] would %s: %s\n", modeLabel(deleteMode), repo)
				} else {
					if err := p.Prune(ctx, repo, deleteMode); err != nil {
						fmt.Fprintf(os.Stderr, "error pruning %s: %v\n", repo, err)
					} else {
						fmt.Printf("%s: %s\n", modeLabel(deleteMode), repo)
					}
				}
			}
			return nil
		},
	}
	pruneCmd.Flags().Bool("dry-run", false, "Show what would be pruned without acting")
	pruneCmd.Flags().Bool("delete", false, "Delete instead of archive")

	serveCmd := &cobra.Command{
		Use:   "serve",
		Short: "Start the HTTP API server",
		RunE: func(cmd *cobra.Command, args []string) error {
			port, _ := cmd.Flags().GetString("port")
			if cfg.PostgresURL == "" {
				return fmt.Errorf("POSTGRES_URL is required for serve command")
			}
			store, err := db.New(cfg.PostgresURL)
			if err != nil {
				return fmt.Errorf("connecting to db: %w", err)
			}
			defer store.Close()
			srv := api.NewServer(store, port)
			fmt.Printf("Listening on :%s\n", port)
			return srv.ListenAndServe()
		},
	}
	serveCmd.Flags().String("port", "8080", "Port to listen on")

	root.AddCommand(validateCmd, validateAllCmd, scoresCmd, pruneCmd, serveCmd)

	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func printResult(r *validator.Result) {
	fmt.Printf("\n=== %s === Score: %d/100\n", r.Repo, r.Score)
	details, _ := json.MarshalIndent(r.Details, "  ", "  ")
	fmt.Printf("  %s\n", details)
	if r.Score < 50 {
		fmt.Println("  STATUS: FLAGGED FOR REMOVAL")
	} else {
		fmt.Println("  STATUS: PASS")
	}
	fmt.Println()
}

func modeLabel(deleteMode bool) string {
	if deleteMode {
		return "deleted"
	}
	return "archived"
}
