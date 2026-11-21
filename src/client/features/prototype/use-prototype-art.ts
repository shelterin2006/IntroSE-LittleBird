import { useEffect } from "react";

export function usePrototypeArt() {
  useEffect(() => {
    window.dispatchEvent(new Event("littlebird:render-prototype"));
  });
}
