package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"github.com/ashklucy5/finishline/backend/internal/app"
	searchmodule "github.com/ashklucy5/finishline/backend/internal/features/search"
)

func executeSearch(
	args []string,
	options cliOptions,
	stdout, stderr io.Writer,
) error {
	if len(args) == 0 {
		printSearchHelp(stdout)
		return nil
	}

	switch args[0] {
	case "documents":
		return executeDocumentSearch(
			args[1:],
			options,
			stdout,
			stderr,
		)
	case "context":
		return executeMemoryContext(
			args[1:], options, stdout, stderr,
		)

	case "query":
		if len(args) < 2 {
			return errors.New(
				"usage: search query TEXT [--type project|task|note|project_decision]",
			)
		}

		queryText := args[1]

		fs := flag.NewFlagSet(
			"search query",
			flag.ContinueOnError,
		)
		fs.SetOutput(stderr)

		entityType := fs.String(
			"type", "",
			"Optional entity type filter",
		)

		limit := fs.Int(
			"limit", 50,
			"Maximum number of results",
		)

		offset := fs.Int(
			"offset", 0,
			"Result offset",
		)

		if err := fs.Parse(args[2:]); err != nil {
			return err
		}

		if fs.NArg() != 0 {
			return fmt.Errorf(
				"unexpected positional arguments: %s",
				strings.Join(fs.Args(), " "),
			)
		}

		return withApplication(
			options,
			func(ctx context.Context, application *app.Application) error {
				if application.Search() == nil {
					return errors.New("Search is unavailable")
				}

				results, err := application.Search().Search(
					ctx,
					searchmodule.SearchQuery{
						Text:       queryText,
						EntityType: searchmodule.EntityType(*entityType),
						Limit:      *limit,
						Offset:     *offset,
					},
				)
				if err != nil {
					return err
				}

				return printSearchResults(stdout, results)
			},
		)

	case "duplicates":
		if len(args) < 2 {
			return errors.New(
				"usage: search duplicates TEXT [--limit N]",
			)
		}

		queryText := args[1]

		fs := flag.NewFlagSet(
			"search duplicates",
			flag.ContinueOnError,
		)
		fs.SetOutput(stderr)

		limit := fs.Int(
			"limit", 10,
			"Maximum number of suggestions",
		)

		if err := fs.Parse(args[2:]); err != nil {
			return err
		}

		if fs.NArg() != 0 {
			return fmt.Errorf(
				"unexpected positional arguments: %s",
				strings.Join(fs.Args(), " "),
			)
		}

		return withApplication(
			options,
			func(ctx context.Context, application *app.Application) error {
				if application.Search() == nil {
					return errors.New("Search is unavailable")
				}

				suggestions, err := application.Search().SuggestDuplicates(
					ctx,
					searchmodule.DuplicateQuery{
						Text:  queryText,
						Limit: *limit,
					},
				)
				if err != nil {
					return err
				}

				return printDuplicateSuggestions(
					stdout,
					suggestions,
				)
			},
		)

	case "help", "--help", "-h":
		printSearchHelp(stdout)
		return nil

	default:
		return fmt.Errorf("unknown search command %q", args[0])
	}
}

func printSearchResults(
	output io.Writer,
	results []searchmodule.SearchResult,
) error {
	writer := tabwriter.NewWriter(
		output, 0, 4, 2, ' ', 0,
	)

	fmt.Fprintln(
		writer,
		"TYPE\tID\tTITLE\tPREVIEW\tRANK",
	)

	for _, result := range results {
		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%s\t%.6f\n",
			result.EntityType,
			result.EntityID.String(),
			result.Title,
			result.Preview,
			result.Rank,
		)
	}

	return writer.Flush()
}

func printDuplicateSuggestions(
	output io.Writer,
	suggestions []searchmodule.DuplicateSuggestion,
) error {
	writer := tabwriter.NewWriter(
		output, 0, 4, 2, ' ', 0,
	)

	fmt.Fprintln(
		writer,
		"TYPE\tID\tTITLE\tSIMILARITY\tPREVIEW",
	)

	for _, suggestion := range suggestions {
		result := suggestion.Result

		fmt.Fprintf(
			writer,
			"%s\t%s\t%s\t%.1f%%\t%s\n",
			result.EntityType,
			result.EntityID.String(),
			result.Title,
			suggestion.Similarity*100,
			result.Preview,
		)
	}

	return writer.Flush()
}

func printSearchHelp(output io.Writer) {
	fmt.Fprintln(output, "Search commands:")

	fmt.Fprintln(
		output,
		"  search documents <index|status|index-pending>",
	)

	fmt.Fprintln(
		output,
		"  search context [--project UUID] [--task UUID] [--text TEXT] [--limit N]",
	)

	fmt.Fprintln(
		output,
		"  search query TEXT [--type project|task|note|project_decision] [--limit N] [--offset N]",
	)

	fmt.Fprintln(
		output,
		"  search duplicates TEXT [--limit N]",
	)
}
