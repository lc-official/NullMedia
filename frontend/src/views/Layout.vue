<template>
  <a-layout style="min-height: 100vh">
    <a-layout-sider
      v-model:collapsed="collapsed"
      collapsible
      style="position: relative"
    >
      <div class="sider-content">
        <div class="logo">
          <div class="logo-content">
            <CloudOutlined
              v-if="collapsed"
              style="font-size: 24px; color: #fff"
            />
            <div v-else class="logo-text">空指针互动直播</div>
          </div>
        </div>
        <div class="menu-container">
          <a-menu
            v-model:selectedKeys="selectedKeys"
            theme="dark"
            mode="inline"
            @click="handleMenuClick"
          >
            <a-menu-item key="/">
              <template #icon>
                <DashboardOutlined />
              </template>
              <span>仪表盘</span>
            </a-menu-item>
            <a-menu-item key="/products">
              <template #icon>
                <AppstoreOutlined />
              </template>
              <span>产品管理</span>
            </a-menu-item>
            <a-menu-item key="/codes">
              <template #icon>
                <KeyOutlined />
              </template>
              <span>验证码管理</span>
            </a-menu-item>
          </a-menu>
        </div>
        <div class="user-section">
          <a-dropdown placement="topLeft">
            <div class="user-info">
              <a-avatar style="background-color: #1890ff">
                {{ authStore.user?.username?.charAt(0)?.toUpperCase() }}
              </a-avatar>
              <span v-if="!collapsed" class="username">{{
                authStore.user?.username
              }}</span>
            </div>
            <template #overlay>
              <a-menu>
                <a-menu-item @click="handleChangePassword">
                  <KeyOutlined />
                  更改密码
                </a-menu-item>
                <a-menu-item @click="handleLogout">
                  <LogoutOutlined />
                  退出登录
                </a-menu-item>
              </a-menu>
            </template>
          </a-dropdown>
        </div>
      </div>
    </a-layout-sider>
    <a-layout-content style="padding: 16px">
      <router-view />
    </a-layout-content>

    <!-- 更改密码模态框 -->
    <a-modal
      v-model:visible="changePasswordModalVisible"
      title="更改密码"
      @ok="handleChangePasswordSubmit"
      @cancel="changePasswordModalVisible = false"
    >
      <a-form
        :model="changePasswordForm"
        layout="vertical"
        :rules="changePasswordFormRules"
      >
        <a-form-item name="currentPassword" label="当前密码">
          <a-input-password
            v-model:value="changePasswordForm.currentPassword"
            placeholder="请输入当前密码"
          />
        </a-form-item>
        <a-form-item name="newPassword" label="新密码">
          <a-input-password
            v-model:value="changePasswordForm.newPassword"
            placeholder="请输入新密码"
          />
        </a-form-item>
        <a-form-item name="confirmPassword" label="确认密码">
          <a-input-password
            v-model:value="changePasswordForm.confirmPassword"
            placeholder="请确认密码"
          />
        </a-form-item>
      </a-form>
    </a-modal>
  </a-layout>
</template>

<script setup lang="ts">
import { ref, watch } from "vue";
import { useRouter, useRoute } from "vue-router";
import { useAuthStore } from "../stores/auth";
import { authApi } from "../api/auth";
import { message } from "ant-design-vue";
import {
  DashboardOutlined,
  AppstoreOutlined,
  KeyOutlined,
  LogoutOutlined,
  CloudOutlined,
} from "@ant-design/icons-vue";
import { Rule } from "ant-design-vue/es/form";

const router = useRouter();
const route = useRoute();
const authStore = useAuthStore();

const collapsed = ref(false);
const selectedKeys = ref<string[]>(["/"]);
const changePasswordModalVisible = ref(false);
const changePasswordForm = ref({
  currentPassword: "",
  newPassword: "",
  confirmPassword: "",
});

const changePasswordFormRules: Record<string, Rule[]> = {
  currentPassword: [{ required: true, message: "请输入当前密码" }],
  newPassword: [
    { required: true, message: "请输入新密码" },
    { min: 6, message: "密码长度至少6位" },
  ],
  confirmPassword: [
    { required: true, message: "请确认密码" },
    {
      validator: (_, value: string) =>
        value === changePasswordForm.value.newPassword
          ? Promise.resolve()
          : Promise.reject("两次输入的密码不一致"),
    },
  ],
};

watch(
  () => route.path,
  (path) => {
    selectedKeys.value = [path];
  },
  { immediate: true }
);

function handleMenuClick({ key }: { key: string }): void {
  router.push(key);
}

function handleLogout(): void {
  authStore.logout();
  router.push("/login");
}

function handleChangePassword(): void {
  changePasswordForm.value = {
    currentPassword: "",
    newPassword: "",
    confirmPassword: "",
  };
  changePasswordModalVisible.value = true;
}

async function handleChangePasswordSubmit(): Promise<void> {
  try {
    // 首先验证当前密码
    const response = await authApi.login(
      authStore.user?.username || "",
      changePasswordForm.value.currentPassword
    );

    // 然后更新密码
    await authApi.updateUser({
      username: authStore.user?.username || "",
      password: changePasswordForm.value.newPassword,
    });

    // 重新登录以获取更新后的用户信息
    const loginResponse = await authApi.login(
      authStore.user?.username || "",
      changePasswordForm.value.newPassword
    );
    authStore.setAuth(loginResponse.token, loginResponse.user);

    // 关闭模态框
    changePasswordModalVisible.value = false;

    // 显示成功消息
    message.success("密码更改成功");
  } catch (err: unknown) {
    const axiosError = err as { response?: { data?: { error?: string } } };
    message.error(
      axiosError.response?.data?.error || "密码更改失败，请检查当前密码是否正确"
    );
  }
}
</script>

<style scoped>
.logo {
  height: 64px;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  transition: all 0.3s ease;
  border-bottom: 2px solid rgba(255, 255, 255, 0.1);
}

.logo-content {
  display: flex;
  align-items: center;
  justify-content: center;
  transition: all 0.3s ease;
  width: 100%;
}

.logo-text {
  color: #fff;
  font-size: 18px;
  font-weight: 600;
  white-space: nowrap;
  transition: opacity 0.3s ease, transform 0.3s ease;
  flex-shrink: 0;
}

.logo-content :deep(.anticon) {
  transition: opacity 0.3s ease, transform 0.3s ease;
  flex-shrink: 0;
}

.sider-content {
  height: 100%;
  display: flex;
  flex-direction: column;
}

.menu-container {
  flex: 1;
  overflow: auto;
}

.user-section {
  padding: 16px;
  background: #001529;
  transition: all 0.3s ease;
  flex-shrink: 0;
}

.user-info {
  display: flex;
  align-items: center;
  cursor: pointer;
  padding: 8px;
  border-radius: 8px;
  transition: background 0.3s;
}

.user-info:hover {
  background: rgba(255, 255, 255, 0.1);
}

.username {
  color: #fff;
  margin-left: 12px;
  font-size: 14px;
  white-space: nowrap;
  transition: opacity 0.3s ease, transform 0.3s ease;
}
</style>
