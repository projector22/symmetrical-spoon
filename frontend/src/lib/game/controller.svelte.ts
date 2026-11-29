// SPDX-License-Identifier: GPL-3.0-or-later
import { api, errorMessage, type Api } from '#lib/api/client.ts';
import type { Game, Preset } from '#lib/api/schemas.ts';
import { draftError, emptyDraft, isComplete, isFinished, nextEmpty, type Draft } from './rules.ts';

export type GameApi = Pick<Api, 'guess' | 'pause' | 'resume' | 'heartbeat' | 'forfeit'>;

/**
 * Holds the state of one game screen: the server's view of the game, the
 * guess being composed and the play-time clock. All mutations go through the
 * API; the controller never scores guesses itself.
 */
export class GameController {
	game: Game;
	draft: Draft;
	selected = $state(0);
	busy = $state(false);
	error = $state<string | null>(null);

	// The clock is seeded from the server's elapsedMs and advanced locally
	// using a monotonic timer, so client/server clock skew never matters.
	#baseMs = $state(0);
	#syncedAt = $state(0);

	readonly #api: GameApi;
	readonly #now: () => number;

	constructor(game: Game, gameApi: GameApi = api, now: () => number = () => performance.now()) {
		this.game = $state(game);
		this.draft = $state(emptyDraft(game.preset.pegs));
		this.#api = gameApi;
		this.#now = now;
		this.#sync(game);
	}

	get preset(): Preset {
		return this.game.preset;
	}

	get finished(): boolean {
		return isFinished(this.game.status);
	}

	get canEdit(): boolean {
		return this.game.status === 'in_progress' && !this.busy;
	}

	get validationError(): string | null {
		return draftError(this.draft, this.preset);
	}

	get canSubmit(): boolean {
		return this.canEdit && isComplete(this.draft) && this.validationError === null;
	}

	get guessesLeft(): number {
		return this.preset.maxGuesses - this.game.turns.length;
	}

	/** Active play time in milliseconds as of the monotonic time `now`. */
	elapsedMs(now: number = this.#now()): number {
		if (!this.game.running) return this.#baseMs;
		return this.#baseMs + Math.max(0, now - this.#syncedAt);
	}

	selectSlot(index: number): void {
		if (this.canEdit) this.selected = index;
	}

	/** Places a colour in the selected slot and moves to the next empty one. */
	pick(colour: number): void {
		if (!this.canEdit) return;
		const draft = [...this.draft];
		draft[this.selected] = colour;
		this.draft = draft;
		const next = nextEmpty(draft, this.selected);
		if (next !== -1) this.selected = next;
	}

	clearSlot(index: number): void {
		if (!this.canEdit) return;
		const draft = [...this.draft];
		draft[index] = null;
		this.draft = draft;
		this.selected = index;
	}

	clearAll(): void {
		if (!this.canEdit) return;
		this.draft = emptyDraft(this.preset.pegs);
		this.selected = 0;
	}

	async submit(): Promise<void> {
		const draft = this.draft;
		if (!this.canSubmit || !isComplete(draft)) return;
		const ok = await this.#run(() => this.#api.guess(this.game.id, draft));
		if (ok) {
			this.draft = emptyDraft(this.preset.pegs);
			this.selected = 0;
		}
	}

	pause(): Promise<boolean> {
		return this.#run(() => this.#api.pause(this.game.id));
	}

	resume(): Promise<boolean> {
		return this.#run(() => this.#api.resume(this.game.id));
	}

	forfeit(): Promise<boolean> {
		return this.#run(() => this.#api.forfeit(this.game.id));
	}

	/** Tells the server the player is still here. Failures are ignored. */
	async heartbeat(): Promise<void> {
		try {
			this.#sync(await this.#api.heartbeat(this.game.id));
		} catch {
			// A missed heartbeat only means idle time may be excluded.
		}
	}

	#sync(game: Game): void {
		this.game = game;
		this.#baseMs = game.elapsedMs;
		this.#syncedAt = this.#now();
	}

	async #run(action: () => Promise<Game>): Promise<boolean> {
		this.busy = true;
		this.error = null;
		try {
			this.#sync(await action());
			return true;
		} catch (err) {
			this.error = errorMessage(err);
			return false;
		} finally {
			this.busy = false;
		}
	}
}
