import { EventsOn } from "../../../wailsjs/runtime/runtime";
import { FinishUpdate, StartUpdate, UpdateStatus as fetchUpdateStatus } from "../../../wailsjs/go/main/App";
import {
  BANNER_ACTION,
  IDLE_STATUS,
  UPDATE_CHANGED_EVENT,
  UPDATE_DISMISSED_STORAGE_KEY,
  bannerFor,
  dismissalAfterNotNow,
  type BannerAction,
  type BannerView,
  type UpdateStatus,
} from "../services/updateBanner";

function readDismissedVersion(): string | null {
  try {
    return localStorage.getItem(UPDATE_DISMISSED_STORAGE_KEY);
  } catch {
    return null; // storage unavailable: show the banner rather than fail
  }
}

function rememberDismissedVersion(version: string): void {
  try {
    localStorage.setItem(UPDATE_DISMISSED_STORAGE_KEY, version);
  } catch {
    // best-effort: without storage the banner just returns next launch
  }
}

class UpdateState {
  status = $state<UpdateStatus>(IDLE_STATUS);
  dismissedVersion = $state<string | null>(readDismissedVersion());
  private unsubscribe: (() => void) | null = null;

  banner = $derived<BannerView | null>(
    bannerFor({ status: this.status, dismissedVersion: this.dismissedVersion }),
  );

  /** Reads the current status once, then follows pushed changes. Stays idle when no backend is present. */
  async init(): Promise<void> {
    this.unsubscribe?.();
    try {
      // Subscribe before the first read so a failed read doesn't silence later pushes.
      this.unsubscribe = EventsOn(UPDATE_CHANGED_EVENT, (next: UpdateStatus) => {
        this.status = next;
      });
      const status = await fetchUpdateStatus();
      if (status?.state) this.status = status as UpdateStatus;
    } catch {
      // Running in a browser or test without the Wails bridge: no updates to show.
    }
  }

  async act(action: BannerAction): Promise<void> {
    switch (action) {
      case BANNER_ACTION.notNow:
        this.dismissedVersion = dismissalAfterNotNow(this.status);
        rememberDismissedVersion(this.dismissedVersion);
        return;
      case BANNER_ACTION.update:
      case BANNER_ACTION.tryAgain:
        await StartUpdate();
        return;
      case BANNER_ACTION.restart:
        await FinishUpdate();
        return;
    }
  }

  /** Back to the launch state; used by tests. */
  reset(): void {
    this.unsubscribe?.();
    this.unsubscribe = null;
    this.status = IDLE_STATUS;
    this.dismissedVersion = readDismissedVersion();
  }
}

export const updateState = new UpdateState();
