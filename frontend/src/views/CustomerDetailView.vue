<script setup lang="ts">
import AppIcon from "@/components/AppIcon.vue";
import { computed, ref, watch } from "vue";
import { useRouter } from "vue-router";
import { useQuery, useMutation, useQueryClient } from "@tanstack/vue-query";
import DataTable from "primevue/datatable";
import Column from "primevue/column";
import Button from "primevue/button";
import Chip from "primevue/chip";
import StatusTag from "@/components/StatusTag.vue";
import PageHeader from "@/components/PageHeader.vue";
import Tabs from "primevue/tabs";
import TabList from "primevue/tablist";
import Tab from "primevue/tab";
import TabPanels from "primevue/tabpanels";
import TabPanel from "primevue/tabpanel";
import Message from "primevue/message";
import { api } from "@/api/client";
import { formatAmount, formatMoney } from "@/utils/money";
import CustomerForm from "@/components/CustomerForm.vue";
import type { WhtType } from "@/composables/withholding";
import {
  emptyCustomerForm,
  buildCustomerPayload,
  type CustomerFormData,
} from "@/components/customerForm";

const props = defineProps<{ customerId: string }>();
const router = useRouter();

interface Customer {
  customer_id: string;
  name: string;
  matching_aliases: string[];
  active: boolean;
  contact_first_name: string | null;
  contact_last_name: string | null;
  contact_email: string | null;
  contact_phone: string | null;
  contact_phone_2: string | null;
  quotation_cc_emails?: string[];
  billing_cc_emails?: string[];
  account_number: string | null;
  website: string | null;
  notes: string | null;
  default_currency: string | null;
  billing_address: string | null;
  billing_address1: string | null;
  billing_address2: string | null;
  billing_country: string | null;
  billing_state: string | null;
  billing_city: string | null;
  billing_postal_code: string | null;
  ship_to_name: string | null;
  shipping_address1: string | null;
  shipping_address2: string | null;
  shipping_country: string | null;
  shipping_state: string | null;
  shipping_city: string | null;
  shipping_postal_code: string | null;
  shipping_phone: string | null;
  shipping_delivery_instructions: string | null;
  default_wht_type?: WhtType;
  default_wht_rate?: string | null;
  default_wht_gross_up?: boolean;
}

interface InvoiceRow {
  invoice_id: string;
  invoice_number: string | null;
  invoice_type: string;
  currency: string;
  amount: string;
  balance_due: string;
  status: string;
  issue_date: string | null;
  due_date: string | null;
}

interface CurrencyAmount {
  currency: string;
  amount: string;
}

interface BillingSummary {
  milestone: InvoiceRow[];
  recurring: InvoiceRow[];
  usage: InvoiceRow[];
  unpaid_invoices: InvoiceRow[];
  total_unpaid: CurrencyAmount[];
  paid_last_12_months: CurrencyAmount[];
  last_invoice_issue_date: string | null;
  last_invoice_id: string | null;
}

const customerQuery = useQuery<Customer>({
  queryKey: ["customer", () => props.customerId],
  queryFn: async () =>
    (await api.get<Customer>(`/customers/${props.customerId}`)).data,
});

const billingQuery = useQuery<BillingSummary>({
  queryKey: ["billing-summary", () => props.customerId],
  queryFn: async () =>
    (await api.get<BillingSummary>(`/customers/${props.customerId}/billing-summary`)).data,
});

const invoicesQuery = useQuery<InvoiceRow[]>({
  queryKey: ["customer-invoices", () => props.customerId],
  queryFn: async () =>
    (await api.get<InvoiceRow[]>(`/customers/${props.customerId}/invoices`)).data,
});

interface RecurringRow {
  template_id: string;
  customer_id: string | null;
  currency: string;
  amount: string;
  schedule_description: string;
  next_run_date: string | null;
  status: string;
}

// The Recurring invoices list, which loads every customer's templates.
const recurringQuery = useQuery<RecurringRow[]>({
  queryKey: ["recurring-template-rows"],
  queryFn: async () =>
    (await api.get<RecurringRow[]>("/invoices/recurring-templates/rows")).data,
});

// This customer's templates, the ended ones last.
const recurringRows = computed(() => {
  const mine = (recurringQuery.data.value ?? []).filter((r) => r.customer_id === props.customerId);
  return [
    ...mine.filter((r) => r.status !== "ENDED"),
    ...mine.filter((r) => r.status === "ENDED"),
  ];
});

interface QuotationRow {
  quotation_id: string;
  quotation_number: string | null;
  currency: string;
  amount: string;
  status: string;
  issue_date: string | null;
  valid_until: string | null;
}

const quotationsQuery = useQuery<QuotationRow[]>({
  queryKey: ["customer-quotations", () => props.customerId],
  queryFn: async () =>
    (
      await api.get<QuotationRow[]>("/quotations", {
        params: { customer_id: props.customerId },
      })
    ).data,
});

const today = new Date();

function daysUntilDue(dueDate: string): number {
  const d = new Date(dueDate + "T00:00:00");
  const diffMs = d.getTime() - today.getTime();
  return Math.round(diffMs / (1000 * 60 * 60 * 24));
}

function isOverdue(row: InvoiceRow): boolean {
  if (row.status !== "OPEN" && row.status !== "SENT" && row.status !== "PARTIAL") return false;
  if (!row.due_date) return false;
  return daysUntilDue(row.due_date) < 0;
}

function dueLabel(row: InvoiceRow): string {
  if (!row.due_date) return "—";
  const days = daysUntilDue(row.due_date);
  if (days < 0) return `Due ${Math.abs(days)} days ago`;
  if (days === 0) return "Due today";
  return `Due in ${days} days`;
}

function invoiceTypeLabel(type: string): string {
  return type.charAt(0) + type.slice(1).toLowerCase();
}

function formatSumList(list: CurrencyAmount[] | undefined): string {
  if (!list || list.length === 0) return "—";
  return list.map((c) => formatMoney(c.amount, c.currency)).join(" · ");
}

const lastItemLabel = computed(() => {
  const s = billingQuery.data.value;
  if (!s || !s.last_invoice_issue_date) return null;
  const d = new Date(s.last_invoice_issue_date + "T00:00:00");
  return `Invoice on ${d.toLocaleDateString(undefined, { month: "short", day: "numeric", year: "numeric" })}`;
});

function displayContactName(c: Customer): string {
  return [c.contact_first_name, c.contact_last_name].filter(Boolean).join(" ").trim();
}

function composedBillingAddress(c: Customer): string {
  const regionLine = [c.billing_state, c.billing_postal_code]
    .filter(Boolean)
    .join(", ");
  const cityCountryLine = [c.billing_city, c.billing_country]
    .filter(Boolean)
    .join(", ");
  const parts = [
    c.billing_address1,
    c.billing_address2,
    regionLine,
    cityCountryLine,
  ].filter(Boolean);
  const composed = parts.join("\n");
  return composed || c.billing_address || "";
}

function goBack() {
  router.push({ name: "customers" });
}

const queryClient = useQueryClient();
// ?tab= reopens the tab an invoice was opened from (see openInvoice).
const TABS = ["overview", "invoices", "quotations", "edit"];
const queryTab = String(router.currentRoute.value.query.tab);
const activeTab = ref<string | number>(TABS.includes(queryTab) ? queryTab : "overview");

function openInvoice(name: "invoice-edit" | "invoice-recurring-edit", id: string) {
  const from = `/customers/${props.customerId}?tab=${activeTab.value}`;
  router.push({ name, params: { id }, query: { from } });
}

const form = ref<CustomerFormData>(emptyCustomerForm());
const saveError = ref<string | null>(null);
const saveOk = ref(false);

function customerToForm(c: Customer): CustomerFormData {
  return {
    name: c.name ?? "",
    matching_aliases: [...(c.matching_aliases ?? [])],
    active: c.active,
    contact_first_name: c.contact_first_name ?? "",
    contact_last_name: c.contact_last_name ?? "",
    contact_email: c.contact_email ?? "",
    contact_phone: c.contact_phone ?? "",
    contact_phone_2: c.contact_phone_2 ?? "",
    quotation_cc_emails: (c.quotation_cc_emails ?? []).join(", "),
    billing_cc_emails: (c.billing_cc_emails ?? []).join(", "),
    account_number: c.account_number ?? "",
    website: c.website ?? "",
    notes: c.notes ?? "",
    default_currency: c.default_currency ?? "IDR",
    billing_address: c.billing_address ?? "",
    billing_address1: c.billing_address1 ?? "",
    billing_address2: c.billing_address2 ?? "",
    billing_country: c.billing_country ?? "",
    billing_state: c.billing_state ?? "",
    billing_city: c.billing_city ?? "",
    billing_postal_code: c.billing_postal_code ?? "",
    ship_to_name: c.ship_to_name ?? "",
    shipping_address1: c.shipping_address1 ?? "",
    shipping_address2: c.shipping_address2 ?? "",
    shipping_country: c.shipping_country ?? "",
    shipping_state: c.shipping_state ?? "",
    shipping_city: c.shipping_city ?? "",
    shipping_postal_code: c.shipping_postal_code ?? "",
    shipping_phone: c.shipping_phone ?? "",
    shipping_delivery_instructions: c.shipping_delivery_instructions ?? "",
    default_wht_type: c.default_wht_type ?? "NONE",
    default_wht_rate: c.default_wht_rate != null ? Number(c.default_wht_rate) : null,
    default_wht_gross_up: c.default_wht_gross_up ?? false,
  };
}

watch(
  () => customerQuery.data.value,
  (c) => {
    if (c) form.value = customerToForm(c);
  },
  { immediate: true },
);

const saveCustomer = useMutation({
  mutationFn: async () =>
    api.patch<Customer>(
      `/customers/${props.customerId}`,
      buildCustomerPayload(form.value),
    ),
  onSuccess: () => {
    saveOk.value = true;
    saveError.value = null;
    queryClient.invalidateQueries({ queryKey: ["customer", () => props.customerId] });
    queryClient.invalidateQueries({ queryKey: ["customers"] });
    queryClient.invalidateQueries({ queryKey: ["billing-summary", () => props.customerId] });
  },
  onError: (err: unknown) => {
    saveOk.value = false;
    const detail = (err as { response?: { data?: { detail?: string } } })?.response?.data?.detail;
    saveError.value = detail ?? "Save failed";
  },
});

// Auto-open Edit tab if navigated here with ?edit=1
watch(
  [() => router.currentRoute.value.query.edit, () => customerQuery.data.value],
  ([flag, cust]) => {
    if (flag && cust) {
      activeTab.value = "edit";
      router.replace({ query: {} });
    }
  },
  { immediate: true },
);
</script>

<template>
  <section>
    <div class="back">
      <Button
        label="Customers"
        text
        size="small"
        @click="goBack">
        <template #icon><AppIcon name="arrow-left" /></template>
      </Button>
    </div>

    <Message v-if="customerQuery.error.value" severity="error" :closable="false">
      Failed to load customer.
    </Message>

    <PageHeader v-if="customerQuery.data.value" eyebrow="02 / Sales" :title="customerQuery.data.value.name">
      <Button
        v-if="activeTab === 'edit'"
        label="Save changes"
        :disabled="!form.name"
        :loading="saveCustomer.isPending.value"
        @click="saveCustomer.mutate()"
      />
      <Button v-else label="Edit customer" severity="secondary" outlined @click="activeTab = 'edit'" />
    </PageHeader>

    <div v-if="customerQuery.data.value" class="cd-layout">
      <aside class="cd-sidebar">
        <div class="cd-card">
          <div class="cd-avatar">
            <AppIcon name="user" />
          </div>

          <div class="cd-group">
            <div class="cd-label">Primary contact</div>
            <div v-if="displayContactName(customerQuery.data.value)" class="cd-strong">
              {{ displayContactName(customerQuery.data.value) }}
            </div>
            <div v-else class="muted">No contact set</div>
            <div v-if="customerQuery.data.value.contact_email" class="cd-line">
              <AppIcon name="mail" />
              <a :href="`mailto:${customerQuery.data.value.contact_email}`">
                {{ customerQuery.data.value.contact_email }}
              </a>
            </div>
            <div v-if="customerQuery.data.value.contact_phone" class="cd-line">
              <AppIcon name="phone" />
              <span>{{ customerQuery.data.value.contact_phone }}</span>
            </div>
            <div v-if="customerQuery.data.value.website" class="cd-line">
              <AppIcon name="link" />
              <a :href="customerQuery.data.value.website" target="_blank" rel="noopener">
                {{ customerQuery.data.value.website }}
              </a>
            </div>
          </div>

          <div class="cd-divider" />

          <div class="cd-group">
            <div class="cd-label">Billing address</div>
            <div v-if="composedBillingAddress(customerQuery.data.value)" class="cd-address">
              {{ composedBillingAddress(customerQuery.data.value) }}
            </div>
            <div v-else class="muted">No address set</div>
          </div>

          <div
            v-if="customerQuery.data.value.account_number || customerQuery.data.value.default_currency"
            class="cd-divider"
          />

          <div v-if="customerQuery.data.value.account_number" class="cd-group">
            <div class="cd-label">Account number</div>
            <div>{{ customerQuery.data.value.account_number }}</div>
          </div>

          <div v-if="customerQuery.data.value.default_currency" class="cd-group">
            <div class="cd-label">Default currency</div>
            <div>{{ customerQuery.data.value.default_currency }}</div>
          </div>

          <div class="cd-divider" />

          <div class="cd-group">
            <div class="cd-label">Status</div>
            <StatusTag :status="customerQuery.data.value.active ? 'ACTIVE' : 'INACTIVE'" />
          </div>

          <div
            v-if="customerQuery.data.value.matching_aliases.length"
            class="cd-group"
          >
            <div class="cd-label">Matching aliases</div>
            <div class="chips">
              <Chip
                v-for="a in customerQuery.data.value.matching_aliases"
                :key="a"
                :label="a"
              />
            </div>
          </div>

          <div class="cd-group">
            <div class="cd-label">Customer ID</div>
            <code class="small">{{ customerQuery.data.value.customer_id }}</code>
          </div>
        </div>
      </aside>

      <div class="cd-main">
        <Tabs v-model:value="activeTab" class="card-tabs">
          <TabList>
            <Tab value="overview">Overview</Tab>
            <Tab value="invoices">Invoices</Tab>
            <Tab value="quotations">Quotations</Tab>
            <Tab value="edit">Edit</Tab>
          </TabList>
          <TabPanels>
          <TabPanel value="overview">
            <div class="kpi-row">
              <div class="kpi">
                <div class="kpi-label">Paid last 12 months</div>
                <div class="kpi-value">
                  {{ formatSumList(billingQuery.data.value?.paid_last_12_months) }}
                </div>
              </div>
              <div class="kpi">
                <div class="kpi-label">Total unpaid</div>
                <div class="kpi-value">
                  {{ formatSumList(billingQuery.data.value?.total_unpaid) }}
                </div>
              </div>
              <div class="kpi">
                <div class="kpi-label">Last item sent</div>
                <div class="kpi-value kpi-link">
                  {{ lastItemLabel ?? "—" }}
                </div>
              </div>
            </div>

            <Message
              v-if="billingQuery.error.value"
              severity="error"
              :closable="false"
            >
              Failed to load billing summary.
            </Message>

            <div class="card-section">
              <div class="section-head">
                <h3 class="card-title">Unpaid invoices</h3>
              </div>
              <DataTable
                :value="billingQuery.data.value?.unpaid_invoices ?? []"
                :loading="billingQuery.isLoading.value"
                size="small"
                striped-rows
                data-key="invoice_id"
              >
                <template #empty>
                  <div class="empty-mini">No unpaid invoices.</div>
                </template>
                <Column header="Status" :style="{ width: '120px' }">
                  <template #body="{ data: row }">
                    <StatusTag v-if="isOverdue(row)" status="OVERDUE" />
                    <StatusTag v-else :status="row.status" />
                  </template>
                </Column>
                <Column header="Type" :style="{ width: '110px' }">
                  <template #body="{ data: row }">
                    {{ invoiceTypeLabel(row.invoice_type) }}
                  </template>
                </Column>
                <Column header="Invoice" body-class="cell-nowrap">
                  <template #body="{ data: row }">
                    <span class="doc-no">{{ row.invoice_id.slice(0, 8) }}</span>
                  </template>
                </Column>
                <Column header="Due" body-class="cell-nowrap">
                  <template #body="{ data: row }">
                    <span :class="{ 'text-danger': isOverdue(row) }">
                      {{ dueLabel(row) }}
                    </span>
                  </template>
                </Column>
                <Column header="Amount" :body-style="{ textAlign: 'right' }" :header-style="{ textAlign: 'right' }">
                  <template #body="{ data: row }">
                    <span class="num">{{ formatAmount(row.balance_due, row.currency) }}</span>
                    <span class="ccy"> {{ row.currency }}</span>
                  </template>
                </Column>
              </DataTable>
            </div>

            <div class="card-section">
              <div class="section-head">
                <h3 class="card-title">Recurring invoices</h3>
              </div>
              <Message v-if="recurringQuery.error.value" severity="error" :closable="false">
                Failed to load recurring invoices.
              </Message>
              <DataTable
                v-else
                :value="recurringRows"
                :loading="recurringQuery.isLoading.value"
                size="small"
                striped-rows
                data-key="template_id"
              >
                <template #empty>
                  <div class="empty-mini">No recurring invoices.</div>
                </template>
                <Column header="Status" :style="{ width: '120px' }">
                  <template #body="{ data: row }">
                    <StatusTag :status="row.status" />
                  </template>
                </Column>
                <Column field="schedule_description" header="Schedule" />
                <Column header="Next" body-class="cell-nowrap">
                  <template #body="{ data: row }">{{ row.next_run_date ?? "—" }}</template>
                </Column>
                <Column header="Amount" body-class="cell-nowrap" :body-style="{ textAlign: 'right' }" :header-style="{ textAlign: 'right' }">
                  <template #body="{ data: row }">
                    <span class="num">{{ formatAmount(row.amount, row.currency) }}</span>
                    <span class="ccy"> {{ row.currency }}</span>
                  </template>
                </Column>
                <Column header="" body-class="cell-nowrap" :body-style="{ textAlign: 'right' }">
                  <template #body="{ data: row }">
                    <Button
                      label="View"
                      size="small"
                      severity="secondary"
                      outlined
                      @click="openInvoice('invoice-recurring-edit', row.template_id)">
                      <template #icon><AppIcon name="eye" /></template>
                    </Button>
                  </template>
                </Column>
              </DataTable>
            </div>
          </TabPanel>

          <TabPanel value="invoices">
            <DataTable
              :value="invoicesQuery.data.value ?? []"
              :loading="invoicesQuery.isLoading.value"
              size="small"
              striped-rows
              data-key="invoice_id"
              :rows="20"
              paginator
            >
              <template #empty>
                <div class="empty-mini">No invoices for this customer.</div>
              </template>
              <Column header="Invoice #" body-class="cell-nowrap">
                <template #body="{ data: row }">
                  <span v-if="row.invoice_number" class="doc-no">{{ row.invoice_number }}</span>
                  <span v-else class="muted">—</span>
                </template>
              </Column>
              <Column header="Status" :style="{ width: '120px' }">
                <template #body="{ data: row }">
                  <StatusTag v-if="isOverdue(row)" status="OVERDUE" />
                  <StatusTag v-else :status="row.status" />
                </template>
              </Column>
              <Column header="Type">
                <template #body="{ data: row }">
                  {{ invoiceTypeLabel(row.invoice_type) }}
                </template>
              </Column>
              <Column field="issue_date" header="Issued" body-class="cell-nowrap cell-muted" />
              <Column field="due_date" header="Due" body-class="cell-nowrap" />
              <Column header="Amount" body-class="cell-nowrap" :body-style="{ textAlign: 'right' }" :header-style="{ textAlign: 'right' }">
                <template #body="{ data: row }">
                  <span class="num">{{ formatAmount(row.amount, row.currency) }}</span>
                  <span class="ccy"> {{ row.currency }}</span>
                </template>
              </Column>
              <Column header="Balance" :body-style="{ textAlign: 'right' }" :header-style="{ textAlign: 'right' }">
                <template #body="{ data: row }">
                  <span class="num">{{ formatAmount(row.balance_due, row.currency) }}</span>
                  <span class="ccy"> {{ row.currency }}</span>
                </template>
              </Column>
              <Column header="" body-class="cell-nowrap" :body-style="{ textAlign: 'right' }">
                <template #body="{ data: row }">
                  <Button
                    label="View"
                    size="small"
                    severity="secondary"
                    outlined
                    @click="openInvoice('invoice-edit', row.invoice_id)">
                    <template #icon><AppIcon name="eye" /></template>
                  </Button>
                </template>
              </Column>
            </DataTable>
          </TabPanel>

          <TabPanel value="quotations">
            <DataTable
              :value="quotationsQuery.data.value ?? []"
              :loading="quotationsQuery.isLoading.value"
              size="small"
              striped-rows
              data-key="quotation_id"
              :rows="20"
              paginator
              selection-mode="single"
              @row-click="(ev) => router.push(`/quotations/${(ev.data as QuotationRow).quotation_id}`)"
            >
              <template #empty>
                <div class="empty-mini">No quotations for this customer.</div>
              </template>
              <Column header="Quote #" body-class="cell-nowrap">
                <template #body="{ data: row }">
                  <span v-if="row.quotation_number" class="doc-no">{{ row.quotation_number }}</span>
                  <span v-else class="muted">—</span>
                </template>
              </Column>
              <Column header="Status" :style="{ width: '120px' }">
                <template #body="{ data: row }">
                  <StatusTag :status="row.status" />
                </template>
              </Column>
              <Column field="issue_date" header="Issued" body-class="cell-nowrap cell-muted" />
              <Column field="valid_until" header="Valid until" body-class="cell-nowrap" />
              <Column header="Amount" :body-style="{ textAlign: 'right' }" :header-style="{ textAlign: 'right' }">
                <template #body="{ data: row }">
                  <span class="num">{{ formatAmount(row.amount, row.currency) }}</span>
                  <span class="ccy"> {{ row.currency }}</span>
                </template>
              </Column>
            </DataTable>
          </TabPanel>

          <TabPanel value="edit">
            <div class="edit-wrap">
              <Message v-if="saveOk" severity="success" :closable="true" @close="saveOk = false">
                Customer updated.
              </Message>
              <Message v-if="saveError" severity="error" role="alert" aria-live="assertive" :closable="true" @close="saveError = null">
                {{ saveError }}
              </Message>

              <CustomerForm v-model="form" />
            </div>
          </TabPanel>
          </TabPanels>
        </Tabs>
      </div>
    </div>
  </section>
</template>

<style scoped>
.back { margin-bottom: 8px; }

.cd-layout {
  display: grid;
  grid-template-columns: 300px 1fr;
  gap: 24px;
  align-items: start;
}
@media (max-width: 900px) {
  .cd-layout { grid-template-columns: 1fr; }
  .cd-sidebar { position: static; }
}

.cd-sidebar { position: sticky; top: 1rem; }
.cd-card {
  background: var(--wb-surface);
  border: 1px solid var(--wb-line);
  padding: 24px;
  display: flex;
  flex-direction: column;
  gap: 16px;
}
.cd-avatar {
  width: 96px; height: 96px;
  border-radius: 50%;
  background: var(--wb-tint);
  color: var(--wb-red);
  display: grid; place-items: center;
  align-self: center;
}
.cd-avatar .app-icon { width: 36px; height: 36px; }

.cd-group { display: flex; flex-direction: column; gap: 6px; }
.cd-label {
  font: 500 11px/1.4 var(--wb-font-sans);
  text-transform: uppercase;
  letter-spacing: 1.2px;
  color: var(--wb-muted-soft);
}
.cd-strong { font-weight: 500; color: var(--wb-ink); }
.cd-line { display: flex; align-items: center; gap: 8px; font-size: 14px; color: var(--wb-ink); min-width: 0; }
.cd-line .app-icon { color: var(--wb-muted-soft); width: 14px; height: 14px; }
.cd-line a { color: var(--wb-red); text-decoration: none; overflow-wrap: anywhere; }
.cd-line a:hover { text-decoration: underline; }
.cd-address { font-size: 14px; line-height: 1.5; white-space: pre-line; color: var(--wb-ink); }
.cd-divider { height: 1px; background: var(--wb-line); }

.cd-main { min-width: 0; }

/* KPI strip at the top of the Overview panel, hairlines between cells. */
.kpi-row {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 1px;
  background: var(--wb-line);
  border-bottom: 1px solid var(--wb-line);
}
@media (max-width: 720px) { .kpi-row { grid-template-columns: 1fr; } }
.kpi { display: flex; flex-direction: column; gap: 8px; background: var(--wb-surface); padding: 22px 24px; min-width: 0; }
.kpi-label { font: 500 11px/1.4 var(--wb-font-sans); letter-spacing: 1.3px; text-transform: uppercase; color: var(--wb-muted-soft); }
.kpi-value { font: 500 22px/1.2 var(--wb-font-display); letter-spacing: -0.6px; color: var(--wb-ink); font-variant-numeric: tabular-nums; overflow-wrap: anywhere; }
.kpi-link { color: var(--wb-red); font-size: 16px; letter-spacing: -0.2px; }

.card-section { margin-top: 0; }
.card-section + .card-section { border-top: 1px solid var(--wb-line); }
.section-head {
  display: flex; justify-content: space-between; align-items: center;
  padding: 18px 24px;
  border-bottom: 1px solid var(--wb-line);
}

.muted { color: var(--wb-muted); }
.small { font-size: 13px; }
.chips { display: flex; flex-wrap: wrap; gap: 6px; }
.chips :deep(.p-chip) {
  padding: 4px 9px;
  border: 1px solid var(--wb-line);
  border-radius: 2px;
  background: transparent;
  color: var(--wb-muted);
  font-size: 13px;
}
.num { font-variant-numeric: tabular-nums; }
.ccy { color: var(--wb-muted-soft); font-size: 12px; margin-left: 2px; }
.text-danger { color: var(--wb-red-fg); }
code { background: var(--wb-tint); color: var(--wb-ink); padding: 2px 6px; font-size: 12px; overflow-wrap: anywhere; }

.edit-wrap {
  display: flex;
  flex-direction: column;
  gap: 14px;
  padding: 24px;
  background: var(--wb-surface-2);
}
</style>
