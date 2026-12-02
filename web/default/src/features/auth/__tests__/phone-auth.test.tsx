import { fireEvent, render, screen, waitFor, within } from "@testing-library/react";
import { beforeEach, expect, it, vi } from "vitest";

import { SMSSection } from "@/features/system-settings/auth/sms-section";
import { SettingsPageProvider } from "@/features/system-settings/components/settings-page-context";

import { PhoneAuthForm } from "../components/phone-auth-form";
import { AccountBindingsTab } from "@/features/profile/components/tabs/account-bindings-tab";
import type { UserProfile } from "@/features/profile/types";

const { post, mutate, redirectTo2FA } = vi.hoisted(() => ({
  post: vi.fn(),
  mutate: vi.fn(),
  redirectTo2FA: vi.fn(),
}));
vi.mock("@/lib/api", () => ({
  api: { post },
  setDashboardAccessToken: vi.fn(),
}));
const status = vi.hoisted(() => ({ sms_auth_enabled: true }));
vi.mock("@/hooks/use-status", () => ({ useStatus: () => ({ status }) }));
vi.mock("../hooks/use-auth-redirect", () => ({
  useAuthRedirect: () => ({ redirectTo2FA }),
}));
vi.mock("@/features/system-settings/hooks/use-update-option", () => ({
  useUpdateOption: () => ({ mutate, isPending: false }),
}));
vi.mock("react-i18next", async (original) => ({
  ...(await original<typeof import("react-i18next")>()),
  useTranslation: () => ({ t: (value: string) => value }),
}));

function enter(label: string | RegExp, value: string) {
  fireEvent.change(screen.getByLabelText(label), { target: { value } });
}

beforeEach(() => {
  vi.clearAllMocks();
  status.sms_auth_enabled = true;
});

function renderBindings(masked_phone?: string) {
  const profile: UserProfile = {
    id: 1,
    username: "test",
    display_name: "Test",
    role: 1,
    group: "default",
    quota: 0,
    used_quota: 0,
    request_count: 0,
    status: 1,
    created_time: 0,
    aff_count: 0,
    aff_quota: 0,
    aff_history_quota: 0,
    masked_phone,
  };
  return render(<AccountBindingsTab profile={profile} onUpdate={vi.fn()} />);
}

it("opens first binding from the mobile card and hides it when SMS is disabled", async () => {
  const page = renderBindings();
  const card = within(screen.getByRole("group", { name: "Mobile number" }));
  expect(card.getByText("Not bound")).toBeVisible();
  expect(screen.queryByLabelText("SMS verification code")).toBeNull();
  fireEvent.click(card.getByRole("button", { name: "Bind" }));
  const dialog = within(await screen.findByRole("dialog", { name: "Bind mobile number" }));
  expect(dialog.getByLabelText("SMS verification code")).toBeVisible();
  expect(dialog.queryByLabelText(/Code sent to/)).toBeNull();
  page.unmount();
  status.sms_auth_enabled = false;
  renderBindings();
  expect(screen.queryByRole("group", { name: "Mobile number" })).toBeNull();
  expect(screen.getByRole("group", { name: "Email" })).toBeVisible();
});

it("submits distinct old and new phone proofs when changing the binding", async () => {
  post.mockResolvedValue({ data: { success: false, message: "fixture" } });
  renderBindings("138****0000");
  const card = within(screen.getByRole("group", { name: "Mobile number" }));
  expect(card.getByText("138****0000")).toBeVisible();
  fireEvent.click(card.getByRole("button", { name: "Change" }));
  await screen.findByRole("dialog", { name: "Change mobile number" });
  enter("New mobile number (+86)", "13800000001");
  enter(/Code sent to/, "111111");
  enter("SMS verification code", "222222");
  fireEvent.click(screen.getByRole("button", { name: "Change mobile number" }));
  await waitFor(() =>
    expect(post).toHaveBeenCalledWith(
      "/api/user/phone/bind",
      expect.objectContaining({
        phone: "13800000001",
        old_code: "111111",
        code: "222222",
      }),
      expect.anything(),
    ),
  );
});

it("continues SMS login at the second factor with the original destination", async () => {
  post.mockResolvedValue({
    data: { success: true, data: { require_2fa: true } },
  });
  render(<PhoneAuthForm purpose="login" redirectTo="/console" />);
  enter("Mobile number (+86)", "13800000002");
  enter("SMS verification code", "123456");
  fireEvent.click(screen.getByRole("button", { name: "Sign in" }));
  await waitFor(() => expect(redirectTo2FA).toHaveBeenCalledWith("/console"));
});

it("preserves the other four configured templates when editing the login template", () => {
  const templates = {
    register: "101",
    login: "102",
    reset: "103",
    bind: "104",
    old: "105",
  };
  const actions = document.createElement("div");
  document.body.append(actions);
  const page = render(
    <SettingsPageProvider actionsContainer={actions}>
      <SMSSection raw={JSON.stringify({ templates })} />
    </SettingsPageProvider>,
  );
  try {
    enter("Login template ID", "202");
    fireEvent.click(screen.getByRole("button", { name: "Save Changes" }));
    const [option] = mutate.mock.calls[0];
    expect(option.key).toBe("TencentSMSConfig");
    expect(JSON.parse(option.value).templates).toEqual({
      ...templates,
      login: "202",
    });
    expect(option.sms_secret_key).toBeUndefined();
    enter("SecretId", "fixture-id");
    expect(screen.getByRole("button", { name: "Save Changes" })).toBeDisabled();
    enter("SecretKey", "fixture-key");
    fireEvent.click(screen.getByRole("button", { name: "Save Changes" }));
    const [withCredentials] = mutate.mock.calls[1];
    expect(withCredentials.sms_secret_id).toBe("fixture-id");
    expect(withCredentials.sms_secret_key).toBe("fixture-key");
    expect(withCredentials.value).not.toContain("fixture-");
  } finally {
    page.unmount();
    actions.remove();
  }
});
