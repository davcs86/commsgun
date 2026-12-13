import { render } from "svelte/server";
import { describe, expect, it } from "vitest";
import Page from "./+page.svelte";

// The view the e2e run cannot reach, since its API always has app ops (scripts/smoke-contract.sh SMOKE_SERVICES).
const text = (html: string) =>
  html
    .replace(/<!--.*?-->/g, "")
    .replace(/<[^>]+>/g, " ")
    .replace(/\s+/g, " ");

describe("the probe page", () => {
  it("without app ops explains and offers no Send", () => {
    const { body } = render(Page, {
      props: {
        data: {
          key: "k",
          options: {
            ok: true,
            data: { app: "ops", available: false, channels: [] },
          },
        },
        form: null,
      } as never,
    });
    expect(text(body)).toContain(
      "App ops is not configured, so probes cannot be sent.",
    );
    expect(body).not.toMatch(/<button[^>]*type="submit"/);
    expect(body).not.toContain('action="/probe"');
  });

  it("with app ops offers the form", () => {
    const { body } = render(Page, {
      props: {
        data: {
          key: "k",
          options: {
            ok: true,
            data: {
              app: "ops",
              available: true,
              channels: [
                {
                  channel: "email",
                  enabled: true,
                  provider: "fake",
                  sender: "probe@commsgun.test",
                },
              ],
            },
          },
        },
        form: null,
      } as never,
    });
    expect(text(body)).not.toContain("is not configured");
    expect(body).toContain('action="/probe"');
  });
});
