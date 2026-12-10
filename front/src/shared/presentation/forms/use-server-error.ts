import { useCallback, useEffect, useState } from 'react';
import type { ServerError } from './map-server-error';

/**
 * Root server error of a form, the 429 lock and focus of the error summary.
 * The summary is focused when requested and visible (it may render a tick later).
 */
export function useServerError(summaryVisible: boolean) {
  const [rootError, setRootError] = useState<ServerError | null>(null);
  const [lockSeconds, setLockSeconds] = useState<number | null>(null);
  const [focusToken, setFocusToken] = useState(0);
  // The summary element, as state: the setter doubles as the callback ref handed to the View.
  const [summaryNode, setSummaryNode] = useState<HTMLDivElement | null>(null);

  useEffect(() => {
    if (lockSeconds === null) return;
    const id = setTimeout(() => {
      setLockSeconds(null);
      setRootError(null);
    }, lockSeconds * 1000);
    return () => clearTimeout(id);
  }, [lockSeconds]);

  useEffect(() => {
    if (focusToken > 0 && summaryVisible) summaryNode?.focus();
  }, [focusToken, summaryVisible, summaryNode]);

  const requestFocus = useCallback(() => setFocusToken((n) => n + 1), []);
  const apply = useCallback((error: ServerError | null) => {
    setRootError(error);
    setLockSeconds(error?.retryAfter ?? null);
  }, []);
  const clear = useCallback(() => {
    setRootError(null);
    setLockSeconds(null);
  }, []);

  return {
    rootError,
    isLocked: lockSeconds !== null,
    apply,
    clear,
    requestFocus,
    summaryRef: setSummaryNode,
  };
}
