package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/ilyasturki/ordo/internal/data"
	"github.com/ilyasturki/ordo/internal/domain"
	"github.com/ilyasturki/ordo/internal/export"
)

func newExportCmd() *cobra.Command {
	var (
		format string
		output string
	)

	cmd := &cobra.Command{
		Use:     "export",
		Aliases: []string{"x"},
		Short:   "Export project to markdown or JSON",
		RunE: func(cmd *cobra.Command, args []string) error {
			store, err := storeFromViper()
			if err != nil {
				return err
			}
			format = strings.ToLower(format)
			if format != "json" && format != "markdown" && format != "md" {
				return fmt.Errorf("unsupported format: %s (use json or markdown)", format)
			}
			selector := projectSelector(cmd, nil)
			project, err := store.LoadProject(selector)
			if err != nil {
				return projectNotFound(selector, err)
			}

			var w io.Writer = cmd.OutOrStdout()
			if output != "" {
				f, err := os.Create(output)
				if err != nil {
					return fmt.Errorf("failed to create output file: %w", err)
				}
				defer f.Close()
				w = f
			}

			switch format {
			case "json":
				raw, err := domain.FileBytes(project)
				if err != nil {
					return err
				}
				if _, err := w.Write(append(raw, '\n')); err != nil {
					return err
				}
			case "markdown", "md":
				images, err := attachmentStore()
				if err != nil {
					return err
				}
				if err := export.ExportMarkdown(project, w, export.Options{Rewrite: images.Absolute}); err != nil {
					return err
				}
			}

			if output != "" {
				writeSuccess(cmd.OutOrStdout(), fmt.Sprintf("Exported project %s to %s", project.Name, output))
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&format, "format", "f", "markdown", "output format: json or markdown")
	cmd.Flags().StringVarP(&output, "output", "o", "", "output file path (defaults to stdout)")

	_ = cmd.RegisterFlagCompletionFunc("format", completeExportFormats)

	return cmd
}

func newImportCmd() *cobra.Command {
	var (
		format string
		name   string
	)

	cmd := &cobra.Command{
		Use:     "import <file>",
		Aliases: []string{"im"},
		Short:   "Import project from markdown or JSON",
		Args:    exactArgs("input"),
		RunE: func(cmd *cobra.Command, args []string) error {
			inputPath := args[0]

			f, err := os.Open(inputPath)
			if err != nil {
				return fmt.Errorf("failed to open input file: %w", err)
			}
			defer f.Close()

			if format == "" {
				ext := strings.ToLower(filepath.Ext(inputPath))
				switch ext {
				case ".json":
					format = "json"
				case ".md", ".markdown":
					format = "markdown"
				default:
					return fmt.Errorf("cannot determine format from extension %q, use --format", ext)
				}
			}

			store, err := storeFromViper()
			if err != nil {
				return err
			}

			format = strings.ToLower(format)
			var project domain.Project
			switch format {
			case "json":
				project, err = importJSON(f, name)
			case "markdown", "md":
				project, err = export.ImportMarkdown(f, name)
			default:
				return fmt.Errorf("unsupported format: %s (use json or markdown)", format)
			}
			if err != nil {
				return err
			}
			if strings.TrimSpace(project.Name) == "" {
				return fmt.Errorf("%w: pass --name <name>", errNoProjectName)
			}
			named(cmd, store, "Imported project: "+project.Name)
			saved, err := store.ImportProject(project)
			if errors.Is(err, data.ErrDuplicateProjectName) {
				return fmt.Errorf("%w: pass --name <another name>", err)
			}
			if err != nil {
				return err
			}
			writeSuccess(cmd.OutOrStdout(), fmt.Sprintf("Imported project: %s (%s)", saved.Name, saved.ID))
			return nil
		},
	}

	cmd.Flags().StringVarP(&format, "format", "f", "", "input format: json or markdown (auto-detected from extension)")
	cmd.Flags().StringVarP(&name, "name", "n", "", "override project name")

	_ = cmd.RegisterFlagCompletionFunc("format", completeExportFormats)

	return cmd
}

func importJSON(r io.Reader, overrideName string) (domain.Project, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return domain.Project{}, err
	}

	p, err := domain.ParseImport(data)
	if err != nil {
		return domain.Project{}, err
	}
	if overrideName != "" {
		p.Name = overrideName
	}
	return p, nil
}
