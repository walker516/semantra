"use client";

import { useEffect } from "react";

export default function Providers({ children }: { children: React.ReactNode }) {
  useEffect(() => {
    if (process.env.NEXT_PUBLIC_API_MOCKING === "enabled") {
      // import("../mocks/browser").then(({ worker }) => worker.start());
    }
  }, []);

  return <>{children}</>;
}
