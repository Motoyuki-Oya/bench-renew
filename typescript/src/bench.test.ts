import assert from "node:assert/strict";
import { test } from "node:test";

import { filterSequential, generate, isImageFile } from "./bench.js";

test("isImageFile matches expected", () => {
  assert.equal(isImageFile("test.txt"), false);
  assert.equal(isImageFile("test.jpg"), true);
  assert.equal(isImageFile("test.png"), true);
  assert.equal(isImageFile("TEST.JPG"), true);
  assert.equal(isImageFile("TEST.PNG"), true);
  assert.equal(isImageFile("testpng"), false);
  assert.equal(isImageFile("testjpg"), false);
});

test("generate has expected shape", () => {
  const list = generate(8);
  assert.equal(list.length, 8);
  assert.deepEqual(list.slice(0, 4), [
    "0abcd.jpg",
    "1aaaa.txt",
    "2dcba.png",
    "3aaa.bbb",
  ]);
});

test("filterSequential filters and sorts descending", () => {
  const list = generate(10_000);
  const result = filterSequential(list);
  // Exactly half of the entries (i % 4 in {0, 2}) are image files.
  assert.equal(result.length, 5_000);
  for (let i = 1; i < result.length; i++) {
    assert.ok(result[i - 1] >= result[i]);
  }
});
