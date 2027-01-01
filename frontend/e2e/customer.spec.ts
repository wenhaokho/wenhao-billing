import { test, expect, type APIRequestContext, type Page } from "@playwright/test";
import { apiPost as post, collectConsoleErrors, statusChip, uniq } from "./helpers";

const LINE = [{ description: "E2E customer line", quantity: "1", unit_price: "360" }];

function newCustomer(api: APIRequestContext) {
  return post<{ customer_id: string }>(api, "/customers", { name: `E2E Customer ${uniq()}`, default_currency: "SGD" });
}

function newTemplate(api: APIRequestContext, customerId: string, startDate: string) {
  return post<{ invoice_id: string }>(api, "/invoices/recurring-template", {
    customer_id: customerId,
    currency: "SGD",
    payment_terms: "",
    schedule: { frequency: "YEARLY", start_date: startDate },
    line_items: LINE,
  });
}

function panel(page: Page, name: string) {
  return page.getByRole("tabpanel", { name, exact: true });
}

test("The customer page lists the customer's recurring invoices", async ({ page }) => {
  const api = page.request;
  const customer = await newCustomer(api);
  const other = await newCustomer(api);
  const ended = await newTemplate(api, customer.customer_id, "2099-03-05");
  const res = await api.patch(`/api/v1/invoices/recurring-templates/${ended.invoice_id}`, { data: { action: "END_NOW" } });
  expect(res.ok(), await res.text()).toBe(true);
  const active = await newTemplate(api, customer.customer_id, "2099-09-14");
  await newTemplate(api, other.customer_id, "2099-11-20");

  const errors = collectConsoleErrors(page);
  await page.goto(`/customers/${customer.customer_id}`);
  const rows = panel(page, "Overview").locator(".card-section", { hasText: "Recurring invoices" }).locator("tbody tr");
  // Only this customer's two, the ended one last.
  await expect(rows).toHaveCount(2);
  await expect(rows.nth(0)).toContainText("2099-09-14");
  await expect(rows.nth(0)).toContainText("360");
  await expect(statusChip(rows.nth(0), "ACTIVE")).toBeVisible();
  await expect(statusChip(rows.nth(1), "ENDED")).toBeVisible();

  await rows.nth(0).getByRole("button", { name: "View" }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/recurring/${active.invoice_id}/edit`));
  expect(errors()).toEqual([]);
});

test("The customer's invoices show their number and open from View", async ({ page }) => {
  const api = page.request;
  const customer = await newCustomer(api);
  const draft = await post<{ invoice_id: string }>(api, "/invoices", {
    customer_id: customer.customer_id,
    currency: "IDR",
    line_items: LINE,
  });
  const res = await api.post(`/api/v1/invoices/${draft.invoice_id}/finalize`);
  expect(res.ok(), await res.text()).toBe(true);
  const { invoice_number } = (await (await api.get(`/api/v1/invoices/${draft.invoice_id}`)).json()) as { invoice_number: string };
  expect(invoice_number).toBeTruthy();

  const errors = collectConsoleErrors(page);
  await page.goto(`/customers/${customer.customer_id}`);
  await page.getByRole("tab", { name: "Invoices", exact: true }).click();
  const row = panel(page, "Invoices").locator("tbody tr");
  await expect(row).toHaveCount(1);
  await expect(row.locator(".doc-no")).toHaveText(invoice_number);

  await row.getByRole("button", { name: "View" }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/${draft.invoice_id}/edit`));
  // Back lands on the tab the invoice was opened from.
  await page.locator(".invoice-form .back").getByRole("button").click();
  await expect(page).toHaveURL(new RegExp(`/customers/${customer.customer_id}`));
  await expect(page.getByRole("tab", { name: "Invoices", exact: true })).toHaveAttribute("aria-selected", "true");
  expect(errors()).toEqual([]);
});
