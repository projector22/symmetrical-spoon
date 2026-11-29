// SPDX-License-Identifier: GPL-3.0-or-later

// Package migrations embeds the goose SQL migrations. Add new files as
// NNNNN_description.sql with "-- +goose Up" and "-- +goose Down" sections.
package migrations

import "embed"

// FS holds every migration file at its root, as goose expects.
//
//go:embed *.sql
var FS embed.FS
