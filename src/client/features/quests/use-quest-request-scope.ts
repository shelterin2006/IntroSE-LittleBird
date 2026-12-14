import { useCallback, useLayoutEffect, useRef } from "react";
import type { RequestScope } from "../../shared/api";
import { useAuth } from "../auth/auth-context";

export function useQuestRequestScope(reference: string) {
  const { sessionSignal, sessionGeneration, isCurrentSession } = useAuth();
  const active = useRef<{ reference: string; generation: number; controller: AbortController }>(null);
  useLayoutEffect(() => {
    const lifetime = { reference, generation: sessionGeneration, controller: new AbortController() };
    active.current = lifetime;
    return () => {
      active.current = null;
      lifetime.controller.abort();
    };
  }, [reference, sessionGeneration]);

  const createScope = useCallback((): RequestScope => {
    const lifetime = active.current;
    return {
      signal: lifetime?.controller.signal,
      isCurrent: () => lifetime !== null && active.current === lifetime && lifetime.reference === reference &&
        lifetime.generation === sessionGeneration && isCurrentSession(sessionGeneration),
    };
  }, [reference, sessionGeneration, isCurrentSession]);

  return { sessionSignal, sessionGeneration, createScope };
}
