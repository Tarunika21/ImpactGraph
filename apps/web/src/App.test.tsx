import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import App from "./App";

const mockReports = [
  {
    id: 1,
    serviceName: "user-service",
    oldVersion: "1.0.0",
    newVersion: "2.0.0",
    createdAt: "2026-10-24T10:00:00Z",
    result: {
      comparison: {
        totalChanges: 1,
        breakingCount: 1,
        changes: [],
      },
      impact: {
        totalConsumers: 1,
        impactedCount: 1,
        impactedConsumers: [],
      },
    },
  },
  {
    id: 2,
    serviceName: "payment-service",
    oldVersion: "1.0.0",
    newVersion: "1.1.0",
    createdAt: "2026-10-25T10:00:00Z",
    result: {
      comparison: {
        totalChanges: 0,
        breakingCount: 0,
        changes: [],
      },
      impact: {
        totalConsumers: 0,
        impactedCount: 0,
        impactedConsumers: [],
      },
    },
  },
];

describe("ImpactGraph App", () => {
  let savedReports: typeof mockReports;
  let reportsFail: boolean;

  beforeEach(() => {
    savedReports = [...mockReports];
    reportsFail = false;
    vi.stubGlobal(
      "fetch",
      vi.fn(async (input: RequestInfo | URL, options?: RequestInit) => {
        const url = String(input);

        if (url === "/health") {
          return {
            ok: true,
            status: 200,
            json: async () => ({
              status: "healthy",
              service: "impactgraph-api",
            }),
          } as Response;
        }

        if (url === "/api/v1/reports") {
          if (reportsFail) {
            return {
              ok: false,
              status: 500,
              text: async () => "Internal server error",
            } as Response;
          }
          return {
            ok: true,
            status: 200,
            json: async () => savedReports,
          } as Response;
        }

        if (url === "/api/v1/analyze" && options?.method === "POST") {
          const report = {
            ...mockReports[0],
            id: 3,
            createdAt: "2026-10-26T10:00:00Z",
          };
          savedReports = [report, ...savedReports];
          return {
            ok: true,
            status: 200,
            json: async () => ({
              reportId: report.id,
              ...report.result,
              riskStatus: "available",
              risk: {
                riskScore: 30,
                severity: "MEDIUM",
                recommendation: "Review before release",
              },
            }),
          } as Response;
        }

        return {
          ok: false,
          status: 404,
          text: async () => "Not found",
        } as Response;
      }),
    );
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("renders the Overview dashboard initially", async () => {
    render(<App />);

    expect(
      screen.getByRole("heading", { name: "Overview" }),
    ).toBeInTheDocument();

    expect(
      screen.getByText(
        "Monitor API contract changes and their downstream impact.",
      ),
    ).toBeInTheDocument();

    expect(await screen.findByText("Go API Connected")).toBeInTheDocument();
  });

  it("displays dashboard statistics from saved reports", async () => {
    render(<App />);

    expect(await screen.findByText("user-service")).toBeInTheDocument();

    expect(screen.getByText("Saved Reports")).toBeInTheDocument();

    expect(screen.getByText("Services Analyzed")).toBeInTheDocument();

    expect(screen.getByText("Breaking Changes Found")).toBeInTheDocument();

    expect(screen.getAllByText("Impacted Consumers").length).toBeGreaterThan(0);

    expect(screen.getByText("payment-service")).toBeInTheDocument();
  });

  it("labels the build without claiming a deployment environment", async () => {
    render(<App />);

    expect(
      screen.getByText(
        import.meta.env.PROD ? "Production build" : "Development build",
      ),
    ).toBeInTheDocument();

    expect(await screen.findByText("Go API Connected")).toBeInTheDocument();
  });

  it("refreshes Overview after a new impact analysis is saved", async () => {
    const user = userEvent.setup();
    render(<App />);

    await screen.findByText("payment-service");
    expect(
      screen.getByText("Saved Reports").closest(".stat-card"),
    ).toHaveTextContent("2");

    await user.click(screen.getByRole("button", { name: /Consumer Impact/ }));
    await user.click(
      screen.getByRole("button", { name: "Run Impact Analysis" }),
    );
    expect(await screen.findByText("Report #3")).toBeInTheDocument();

    await user.click(screen.getByRole("button", { name: /Overview/ }));

    await waitFor(() => {
      expect(
        screen.getByText("Saved Reports").closest(".stat-card"),
      ).toHaveTextContent("3");
      expect(
        screen.getByText("Breaking Changes Found").closest(".stat-card"),
      ).toHaveTextContent("2");
      expect(screen.getAllByText("user-service")).toHaveLength(2);
      expect(
        screen.getAllByText("Impacted Consumers")[0].closest(".stat-card"),
      ).toHaveTextContent("2");
      expect(
        screen.getByText("Services Analyzed").closest(".stat-card"),
      ).toHaveTextContent("2");
    });
  });

  it("clears a previous dashboard error when returning to Overview", async () => {
    reportsFail = true;
    const user = userEvent.setup();
    render(<App />);

    expect(await screen.findByRole("alert")).toHaveTextContent(
      "Report API returned 500",
    );
    await user.click(screen.getByRole("button", { name: /API Comparison/ }));
    reportsFail = false;
    await user.click(screen.getByRole("button", { name: /Overview/ }));

    expect(await screen.findByText("payment-service")).toBeInTheDocument();
    expect(screen.queryByRole("alert")).not.toBeInTheDocument();
  });

  it("opens API Comparison from the sidebar", async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(screen.getByRole("button", { name: /API Comparison/ }));

    expect(
      screen.getByRole("heading", { name: "API Comparison" }),
    ).toBeInTheDocument();

    expect(
      screen.getByRole("button", { name: "Compare Specifications" }),
    ).toBeInTheDocument();
  });

  it("opens API Comparison from New Analysis", async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(screen.getByRole("button", { name: /New Analysis/ }));

    expect(
      screen.getByRole("heading", { name: "API Comparison" }),
    ).toBeInTheDocument();
  });

  it("opens Consumer Impact from the sidebar", async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(screen.getByRole("button", { name: /Consumer Impact/ }));

    expect(
      screen.getByRole("heading", { name: "Consumer Impact" }),
    ).toBeInTheDocument();

    expect(
      screen.getByRole("button", { name: "Run Impact Analysis" }),
    ).toBeInTheDocument();
  });

  it("opens Report History from the sidebar", async () => {
    const user = userEvent.setup();
    render(<App />);

    await user.click(screen.getByRole("button", { name: /Report History/ }));

    expect(
      screen.getByRole("heading", { name: "Report History" }),
    ).toBeInTheDocument();

    expect(await screen.findByText("user-service")).toBeInTheDocument();
  });

  it("shows an error when the report API fails", async () => {
    vi.mocked(fetch).mockImplementation(async (input: RequestInfo | URL) => {
      if (String(input) === "/health") {
        return {
          ok: true,
          status: 200,
          json: async () => ({
            status: "healthy",
            service: "impactgraph-api",
          }),
        } as Response;
      }

      return {
        ok: false,
        status: 500,
        text: async () => "Internal server error",
      } as Response;
    });

    render(<App />);

    expect(
      await screen.findByText("Report API returned 500"),
    ).toBeInTheDocument();
  });
});
