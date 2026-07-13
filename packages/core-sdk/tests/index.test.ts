import { expect, test } from "vitest";
import { VelaFetchClient } from "../src";

test("exports VelaFetchClient", () => {
  expect(VelaFetchClient).toBeInstanceOf(Function);
});
