// src/features/common/components/__tests__/Header.test.tsx

import { render, screen } from "@testing-library/react";
import Header from "../Header";

describe("Header", () => {
  test("renders title text", () => {
    render(<Header />);
    expect(screen.getByText("TEST")).toBeInTheDocument();
  });

  test("renders menu icon button", () => {
    render(<Header />);
    expect(
      screen.getByRole("button", { name: /open sidebar/i })
    ).toBeInTheDocument();
  });

  test("renders logout icon button", () => {
    render(<Header />);
    expect(screen.getByRole("button", { name: /logout/i })).toBeInTheDocument();
  });
});
