/** What the update banner shows for a given updater status. Pure, so the rules are testable without a page. */

export const PRODUCT_NAME = "Book Tracker";

/** Wails event the backend emits (with a Snapshot payload) on every updater state change. */
export const UPDATE_CHANGED_EVENT = "update:changed";

/** localStorage key holding the version the reader chose "Not now" for. */
export const UPDATE_DISMISSED_STORAGE_KEY = "book-tracker.update.dismissedVersion";

export const UPDATE_STATE = {
  idle: "idle",
  available: "available",
  downloading: "downloading",
  ready: "ready",
  failed: "failed",
} as const;

export type UpdateState = (typeof UPDATE_STATE)[keyof typeof UPDATE_STATE];

export interface UpdateStatus {
  state: UpdateState;
  version: string;
  message: string;
}

export const IDLE_STATUS: UpdateStatus = { state: UPDATE_STATE.idle, version: "", message: "" };

export const BANNER_ACTION = {
  update: "update",
  notNow: "notNow",
  restart: "restart",
  tryAgain: "tryAgain",
} as const;

export type BannerAction = (typeof BANNER_ACTION)[keyof typeof BANNER_ACTION];

export const BANNER_ACTION_LABEL: Record<BannerAction, string> = {
  [BANNER_ACTION.update]: "Update",
  [BANNER_ACTION.notNow]: "Not now",
  [BANNER_ACTION.restart]: "Restart to finish",
  [BANNER_ACTION.tryAgain]: "Try again",
};

export interface BannerView {
  text: string;
  actions: BannerAction[];
}

export function bannerFor({
  status,
  dismissedVersion,
}: {
  status: UpdateStatus;
  dismissedVersion: string | null;
}): BannerView | null {
  if (status.state === UPDATE_STATE.idle) return null;
  if (dismissedVersion !== null && status.version === dismissedVersion) return null;
  const { version, message } = status;
  switch (status.state) {
    case UPDATE_STATE.available:
      return { text: `${PRODUCT_NAME} ${version} is available.`, actions: [BANNER_ACTION.update, BANNER_ACTION.notNow] };
    case UPDATE_STATE.downloading:
      return { text: `Downloading ${PRODUCT_NAME} ${version}…`, actions: [] };
    case UPDATE_STATE.ready:
      return { text: `${PRODUCT_NAME} ${version} is ready.`, actions: [BANNER_ACTION.restart] };
    case UPDATE_STATE.failed:
      // The backend words failures as complete sentences; show them as-is.
      return { text: message, actions: [BANNER_ACTION.tryAgain, BANNER_ACTION.notNow] };
    default:
      return null;
  }
}

/** The version to stay quiet about after "Not now"; a later, different version is not covered. */
export function dismissalAfterNotNow(status: UpdateStatus): string {
  return status.version;
}
