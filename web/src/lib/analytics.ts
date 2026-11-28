const WEBSITE_ID = "71f65b0f-bf44-4d3d-acbf-5eac659657fc";

// The private build answers on the user's own machine: only the public site counts visits.
export function loadAnalytics(): void {
  if (import.meta.env.ORDO_WEB !== "site" || import.meta.env.DEV) {
    return;
  }

  const script = document.createElement("script");
  script.src = "https://analytics.ilyasturki.com/script.js";
  script.defer = true;
  script.dataset.websiteId = WEBSITE_ID;
  script.dataset.domains = "ordo.ilyasturki.com";
  document.head.append(script);
}
