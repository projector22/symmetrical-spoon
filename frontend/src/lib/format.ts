// SPDX-License-Identifier: GPL-3.0-or-later

/** Formats a duration as m:ss, or h:mm:ss from one hour. */
export function formatDuration(ms: number): string {
	const total = Math.max(0, Math.floor(ms / 1000));
	const h = Math.floor(total / 3600);
	const m = Math.floor((total % 3600) / 60);
	const s = total % 60;
	const ss = String(s).padStart(2, '0');
	if (h > 0) return `${h}:${String(m).padStart(2, '0')}:${ss}`;
	return `${m}:${ss}`;
}

/** Formats an optional duration, using an em dash for missing values. */
export function formatOptionalDuration(ms: number | null): string {
	return ms === null ? '—' : formatDuration(ms);
}

export function formatPercent(rate: number): string {
	return `${Math.round(rate * 100)}%`;
}

export function formatAverage(value: number | null): string {
	return value === null ? '—' : value.toFixed(1);
}

export function formatDateTime(iso: string, locale?: string): string {
	return new Intl.DateTimeFormat(locale, { dateStyle: 'medium', timeStyle: 'short' }).format(
		new Date(iso)
	);
}

const units: [Intl.RelativeTimeFormatUnit, number][] = [
	['day', 86_400_000],
	['hour', 3_600_000],
	['minute', 60_000]
];

/** A short relative time such as "5 minutes ago". */
export function relativeTime(iso: string, now: number = Date.now(), locale?: string): string {
	const diff = new Date(iso).getTime() - now;
	const rtf = new Intl.RelativeTimeFormat(locale, { numeric: 'auto' });
	for (const [unit, size] of units) {
		if (Math.abs(diff) >= size) {
			return rtf.format(Math.round(diff / size), unit);
		}
	}
	return 'just now';
}
