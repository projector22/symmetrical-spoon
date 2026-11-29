// SPDX-License-Identifier: GPL-3.0-or-later
// The app is a client-rendered SPA: the Go backend serves index.html for
// every route and the API provides all data.
export const ssr = false;
export const prerender = false;
export const trailingSlash = 'never';
