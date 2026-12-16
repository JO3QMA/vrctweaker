import { describe, expect, it } from "vitest";
import { flushPromises, mount } from "@vue/test-utils";
import { createI18n } from "vue-i18n";
import SelfProfileEditForm from "../SelfProfileEditForm.vue";
import type { UserCacheDTO } from "../../wails/app";

const i18n = createI18n({
  legacy: false,
  locale: "ja",
  messages: {
    ja: {
      common: { cancel: "キャンセル" },
      formValidation: { maxLength: "{max}文字以内" },
      selfProfile: {
        edit: {
          pronouns: "代名詞",
          bio: "自己紹介",
          bioLinks: "リンク",
          bioLinkPlaceholder: "https://",
          addBioLink: "追加",
          removeBioLink: "削除",
          bioLinkInvalid: "無効",
          statusOnDashboard: "ダッシュボード",
          openDashboard: "開く",
          save: "保存",
        },
      },
    },
  },
});

const baseUser: UserCacheDTO = {
  vrcUserId: "usr_test",
  displayName: "Test",
  status: "active",
  isFavorite: false,
  lastUpdated: "2025-01-01T00:00:00Z",
  bio: "hello",
  pronouns: "they/them",
  bioLinksJson: JSON.stringify(["https://example.com"]),
};

describe("SelfProfileEditForm", () => {
  it("emits save payload after validation", async () => {
    const wrapper = mount(SelfProfileEditForm, {
      props: { initial: baseUser },
      global: {
        plugins: [i18n],
        stubs: { RouterLink: true },
      },
    });
    await wrapper
      .get('[data-testid="self-profile-edit-save"]')
      .trigger("click");
    await flushPromises();
    expect(wrapper.emitted("save")?.[0]?.[0]).toMatchObject({
      bio: "hello",
      pronouns: "they/them",
      bioLinks: ["https://example.com"],
    });
  });

  it("emits cancel", async () => {
    const wrapper = mount(SelfProfileEditForm, {
      props: { initial: baseUser },
      global: {
        plugins: [i18n],
        stubs: { RouterLink: true },
      },
    });
    await wrapper
      .get('[data-testid="self-profile-edit-cancel"]')
      .trigger("click");
    expect(wrapper.emitted("cancel")).toHaveLength(1);
  });
});
