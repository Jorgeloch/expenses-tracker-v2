// @vitest-environment node
import { existsSync, readFileSync } from 'node:fs';
import { resolve } from 'node:path';
import { describe, expect, it } from 'vitest';
// @ts-expect-error plain ESM script without types
import { CORE_DOC_PATH, OUTPUT_PATH, generate } from '../../../../scripts/generate-api-types.mjs';

describe('generated core types (ADR 0027)', () => {
  it('finds the core OpenAPI doc (fails, never skips, when missing)', () => {
    expect(existsSync(resolve(__dirname, '../../../..', CORE_DOC_PATH))).toBe(true);
  });
  it('matches what core-schema.d.ts was generated from', async () => {
    const generated: string = await generate();
    const committed = readFileSync(resolve(__dirname, '../../../..', OUTPUT_PATH), 'utf8');
    expect(committed).toBe(generated);
  });
});
