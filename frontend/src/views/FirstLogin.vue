<template>
  <div class="first-login-container">
    <a-card class="first-login-card" title="首次登录设置">
      <a-form
        :model="formState"
        @finish="handleUpdate"
        layout="vertical"
        :rules="formRules"
      >
        <a-form-item name="username" label="新用户名">
          <a-input
            v-model:value="formState.username"
            placeholder="请输入新用户名"
            size="large"
          />
        </a-form-item>

        <a-form-item name="password" label="新密码">
          <a-input-password
            v-model:value="formState.password"
            placeholder="请输入新密码"
            size="large"
          />
        </a-form-item>

        <a-form-item name="confirmPassword" label="确认密码">
          <a-input-password
            v-model:value="formState.confirmPassword"
            placeholder="请确认密码"
            size="large"
          />
        </a-form-item>

        <a-form-item v-if="error">
          <a-alert :message="error" type="error" show-icon />
        </a-form-item>

        <a-form-item>
          <a-button
            type="primary"
            html-type="submit"
            :loading="loading"
            block
            size="large"
          >
            保存设置
          </a-button>
        </a-form-item>
      </a-form>
    </a-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from "vue";
import { useRouter } from "vue-router";
import { useAuthStore } from "../stores/auth";
import { authApi } from "../api/auth";
import { Rule } from "ant-design-vue/es/form";
import { message } from "ant-design-vue";

const router = useRouter();
const authStore = useAuthStore();

const formState = reactive({
  username: authStore.user?.username || "",
  password: "",
  confirmPassword: "",
});

const formRules: Record<string, Rule[]> = {
  username: [{ required: true, message: "请输入新用户名" }],
  password: [
    { required: true, message: "请输入新密码" },
    { min: 6, message: "密码长度至少6位" },
  ],
  confirmPassword: [
    { required: true, message: "请确认密码" },
    {
      validator: (_, value: string) =>
        value === "" || value === formState.password
          ? Promise.resolve()
          : Promise.reject(new Error("两次输入的密码不一致")),
    },
  ],
};

const loading = ref(false);
const error = ref("");

onMounted(() => {
  // 如果用户不是首次登录，跳转到首页
  if (!authStore.user?.is_first_login) {
    router.push("/");
  }
});

async function handleUpdate(): Promise<void> {
  loading.value = true;
  error.value = "";

  try {
    await authApi.updateUser({
      username: formState.username,
      password: formState.password,
    });

    // 重新登录以获取更新后的用户信息
    const response = await authApi.login(
      formState.username,
      formState.password
    );
    authStore.setAuth(response.token, response.user);

    message.success("密码设置成功");
    router.push("/");
  } catch (err: unknown) {
    const axiosError = err as { response?: { data?: { error?: string } } };
    const errorMessage = axiosError.response?.data?.error || "更新失败，请重试";
    error.value = errorMessage;
    message.error(errorMessage);
  } finally {
    loading.value = false;
  }
}
</script>

<style scoped>
.first-login-container {
  min-height: 100vh;
  display: flex;
  justify-content: center;
  align-items: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.first-login-card {
  width: 400px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}
</style>
