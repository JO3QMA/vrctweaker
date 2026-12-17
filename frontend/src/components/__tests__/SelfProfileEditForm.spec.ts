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
          bioLinksTrimmedFromCache: "最大3件までです。",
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
      bioLinks: ["https://example.com/"],
    });
  });

  it("trims excess cached bio links and shows warning", async () => {
    const many = JSON.stringify([
      "https://one.example",
      "https://two.example",
      "https://three.example",
      "https://four.example",
    ]);
    const wrapper = mount(SelfProfileEditForm, {
      props: {
        initial: { ...baseUser, bioLinksJson: many },
      },
      global: {
        plugins: [i18n],
        stubs: { RouterLink: true },
      },
    });
    await flushPromises();
    expect(wrapper.text()).toContain("最大3件");
    expect(wrapper.findAll(".bio-link-row")).toHaveLength(3);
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
