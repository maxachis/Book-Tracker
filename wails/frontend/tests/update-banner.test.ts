import { describe, expect, it } from "vitest";
import {
  BANNER_ACTION,
  UPDATE_STATE,
  bannerFor,
  dismissalAfterNotNow,
  type UpdateStatus,
} from "../src/lib/services/updateBanner";

const status = (state: UpdateStatus["state"], version = "0.9.0", message = ""): UpdateStatus => ({
  state,
  version,
  message,
});

// The banner is the only place the reader learns an update exists, so each
// updater state must map to exactly the words and buttons the spec promises.
describe("bannerFor", () => {
  it("shows nothing while idle", () => {
    expect(bannerFor({ status: status(UPDATE_STATE.idle, ""), dismissedVersion: null })).toBeNull();
  });

  it("offers Update and Not now when a newer version is available", () => {
    expect(bannerFor({ status: status(UPDATE_STATE.available), dismissedVersion: null })).toEqual({
      text: "Book Tracker 0.9.0 is available.",
      actions: [BANNER_ACTION.update, BANNER_ACTION.notNow],
    });
  });

  it("shows progress with no buttons while downloading", () => {
    expect(bannerFor({ status: status(UPDATE_STATE.downloading), dismissedVersion: null })).toEqual({
      text: "Downloading Book Tracker 0.9.0…",
      actions: [],
    });
  });

  it("offers a restart once the update is ready", () => {
    expect(bannerFor({ status: status(UPDATE_STATE.ready), dismissedVersion: null })).toEqual({
      text: "Book Tracker 0.9.0 is ready.",
      actions: [BANNER_ACTION.restart],
    });
  });

  // The backend already words the failure as a full sentence (the checksum case has its
  // own), so the banner shows it as-is rather than adding a second prefix.
  it("shows the backend's failure sentence unchanged and offers Try again and Not now", () => {
    const message = "The update could not be installed: disk full";
    expect(
      bannerFor({ status: status(UPDATE_STATE.failed, "0.9.0", message), dismissedVersion: null }),
    ).toEqual({
      text: message,
      actions: [BANNER_ACTION.tryAgain, BANNER_ACTION.notNow],
    });
  });

  it("hides the banner for a version the reader dismissed", () => {
    expect(bannerFor({ status: status(UPDATE_STATE.available), dismissedVersion: "0.9.0" })).toBeNull();
  });

  it("shows again when a newer version than the dismissed one appears", () => {
    expect(bannerFor({ status: status(UPDATE_STATE.available, "0.10.0"), dismissedVersion: "0.9.0" })).not.toBeNull();
  });

  it("shows nothing for an unknown state", () => {
    expect(bannerFor({ status: status("bogus" as never), dismissedVersion: null })).toBeNull();
  });
});

describe("dismissalAfterNotNow", () => {
  it("remembers only the version currently on offer", () => {
    expect(dismissalAfterNotNow(status(UPDATE_STATE.available, "0.9.0"))).toBe("0.9.0");
  });
});
