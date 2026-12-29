import { describe, expect, test } from "vite-plus/test";
import {
  isDevelopment,
  isNightly,
  isFork,
  getReleaseName,
  getShortVersion,
  isNewVersionAvailable,
} from "./version";

const DEV = "0.0.0";
const NIGHTLY = "0.304.0-dev.1712345678";
const STABLE = "0.303.1";
const FORK = "0.303.1+isarrider";

describe("isDevelopment", () => {
  test("only dev builds", () => {
    expect(isDevelopment(DEV)).toBe(true);
    expect(isDevelopment(NIGHTLY)).toBe(false);
    expect(isDevelopment(STABLE)).toBe(false);
  });
});

describe("isNightly", () => {
  test("only pre-release versions", () => {
    expect(isNightly(DEV)).toBe(false);
    expect(isNightly(NIGHTLY)).toBe(true);
    expect(isNightly(STABLE)).toBe(false);
  });
});

describe("isFork", () => {
  test("only builds with a fork name", () => {
    expect(isFork(DEV)).toBe(false);
    expect(isFork(NIGHTLY)).toBe(false);
    expect(isFork(STABLE)).toBe(false);
    expect(isFork(FORK)).toBe(true);
  });
});

describe("getReleaseName", () => {
  test("maps version to release name", () => {
    expect(getReleaseName(DEV)).toBe("development");
    expect(getReleaseName(NIGHTLY)).toBe("nightly");
    expect(getReleaseName(STABLE)).toBe("stable");
    expect(getReleaseName(FORK)).toBe("fork");
  });
});

describe("getShortVersion", () => {
  test("formats version", () => {
    expect(getShortVersion(DEV)).toBe("dev build");
    expect(getShortVersion(NIGHTLY)).toBe("v0.304.0-dev.1712345678");
    expect(getShortVersion(STABLE)).toBe("v0.303.1");
  });
});

describe("isNewVersionAvailable", () => {
  test("never for dev or nightly builds", () => {
    expect(isNewVersionAvailable(DEV, "0.303.1")).toBe(false);
    expect(isNewVersionAvailable(NIGHTLY, "0.304.0")).toBe(false);
  });
  test("only when available differs", () => {
    expect(isNewVersionAvailable(STABLE, "0.303.1")).toBe(false);
    expect(isNewVersionAvailable("0.303.0", "0.303.1")).toBe(true);
    expect(isNewVersionAvailable(STABLE, undefined)).toBe(false);
    // the backend only reports releases that are newer than the one the fork is based on
    expect(isNewVersionAvailable(FORK, undefined)).toBe(false);
    expect(isNewVersionAvailable(FORK, "0.304.0")).toBe(true);
  });
});
