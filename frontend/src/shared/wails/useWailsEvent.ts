import { useEffect, useRef } from "react";
import { Events } from "@wailsio/runtime";

export function useWailsEvent<T>(
  eventName: string,
  handler: (data: T) => void
): void {
  const handlerRef = useRef(handler);

  useEffect(() => {
    handlerRef.current = handler;
  }, [handler]);

  useEffect(() => {
    const unsubscribe = Events.On(eventName, (event) => {
      handlerRef.current(event.data as T);
    });

    return () => {
      unsubscribe();
    };
  }, [eventName]);
}
