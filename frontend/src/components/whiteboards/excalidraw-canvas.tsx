"use client";

import { useMemo } from "react";
import { useTheme } from "next-themes";
import { Excalidraw } from "@excalidraw/excalidraw";
import "@excalidraw/excalidraw/index.css";
import type {
  AppState,
  BinaryFiles,
  ExcalidrawInitialDataState,
} from "@excalidraw/excalidraw/types";
import type {
  ExcalidrawElement,
  OrderedExcalidrawElement,
} from "@excalidraw/excalidraw/element/types";
import type { StoredScene } from "@/lib/types";

export interface CanvasScene {
  elements: readonly OrderedExcalidrawElement[];
  appState: AppState;
  files: BinaryFiles;
}

export default function ExcalidrawCanvas({
  initialScene,
  onChange,
}: {
  initialScene: StoredScene;
  onChange: (scene: CanvasScene) => void;
}) {
  const { resolvedTheme } = useTheme();
  const initialData = useMemo<ExcalidrawInitialDataState>(() => {
    const storedAppState = initialScene.appState ?? {};
    const appState = {
      ...storedAppState,
      viewBackgroundColor:
        typeof storedAppState.viewBackgroundColor === "string"
          ? storedAppState.viewBackgroundColor
          : "#fffdf8",
    } as Partial<AppState>;

    return {
      type: "excalidraw",
      version: 2,
      elements: (initialScene.elements ?? []) as unknown as ExcalidrawElement[],
      appState,
      files: (initialScene.files ?? {}) as BinaryFiles,
      scrollToContent: true,
    };
  }, [initialScene]);

  return (
    <div className="h-full w-full">
      <Excalidraw
        initialData={initialData}
        onChange={(elements, appState, files) =>
          onChange({ elements, appState, files })
        }
        theme={resolvedTheme === "dark" ? "dark" : "light"}
      />
    </div>
  );
}
