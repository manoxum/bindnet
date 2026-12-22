import { useState } from "react";
import { useForm } from "react-hook-form";
import { zodResolver } from "@hookform/resolvers/zod";
import { z } from "zod";
import { Navigate } from "react-router-dom";
import { toast } from "sonner";
import { ArrowRight, Eye, EyeOff, KeyRound, ShieldCheck, UserRound } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { useLogin, useSession } from "@/hooks/useAuth";
import { ApiError } from "@/lib/api";
import { BrandMark } from "@/components/BrandMark";
import { LoginShowcase } from "@/components/login/LoginShowcase";

const loginSchema = z.object({
  username: z.string().min(1, "Informe o usuário"),
  password: z.string().min(1, "Informe a senha"),
});
type LoginForm = z.infer<typeof loginSchema>;

export function LoginPage() {
  const { data: session } = useSession();
  const login = useLogin();
  const [showPassword, setShowPassword] = useState(false);
  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginForm>({ resolver: zodResolver(loginSchema) });

  if (session?.username) {
    return <Navigate to="/" replace />;
  }

  async function onSubmit(data: LoginForm) {
    try {
      await login.mutateAsync(data);
    } catch (error) {
      const message = error instanceof ApiError ? error.message : "Falha ao entrar";
      toast.error(message || "Usuário ou senha inválidos");
    }
  }

  return (
    <main className="grid min-h-screen bg-background lg:grid-cols-[1.1fr_0.9fr]">
      <LoginShowcase />

      <section className="flex flex-col justify-center px-5 py-10 sm:px-10 lg:px-16">
        <div className="login-reveal mx-auto w-full max-w-md" style={{ animationDelay: "80ms" }}>
          <div className="mb-8 flex items-center gap-3 lg:hidden">
            <BrandMark className="h-11 w-11" />
            <span className="text-xl font-semibold tracking-tight">bindnet</span>
          </div>

          <h2 className="text-3xl font-semibold tracking-tight sm:text-4xl">Bem-vindo de volta</h2>
          <p className="mt-2 text-base leading-relaxed text-muted-foreground">
            Entre com as credenciais definidas durante a instalação do Bindnet.
          </p>

          <form className="mt-8 space-y-5" onSubmit={handleSubmit(onSubmit)} noValidate>
            <div className="space-y-2">
              <Label htmlFor="username" className="text-sm">Usuário</Label>
              <div className="relative">
                <UserRound className="pointer-events-none absolute left-3.5 top-1/2 h-[1.125rem] w-[1.125rem] -translate-y-1/2 text-muted-foreground" />
                <Input
                  id="username"
                  autoComplete="username"
                  autoFocus
                  aria-invalid={!!errors.username}
                  className="h-12 pl-11 text-base"
                  {...register("username")}
                />
              </div>
              {errors.username && <p className="text-sm font-medium text-destructive">{errors.username.message}</p>}
            </div>

            <div className="space-y-2">
              <Label htmlFor="password" className="text-sm">Senha</Label>
              <div className="relative">
                <KeyRound className="pointer-events-none absolute left-3.5 top-1/2 h-[1.125rem] w-[1.125rem] -translate-y-1/2 text-muted-foreground" />
                <Input
                  id="password"
                  type={showPassword ? "text" : "password"}
                  autoComplete="current-password"
                  aria-invalid={!!errors.password}
                  className="h-12 pl-11 pr-12 text-base"
                  {...register("password")}
                />
                <button
                  type="button"
                  className="absolute right-2.5 top-1/2 flex h-9 w-9 -translate-y-1/2 items-center justify-center rounded-md text-muted-foreground transition-colors hover:bg-muted hover:text-foreground focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
                  onClick={() => setShowPassword((visible) => !visible)}
                  aria-label={showPassword ? "Ocultar senha" : "Mostrar senha"}
                >
                  {showPassword ? <EyeOff className="h-[1.125rem] w-[1.125rem]" /> : <Eye className="h-[1.125rem] w-[1.125rem]" />}
                </button>
              </div>
              {errors.password && <p className="text-sm font-medium text-destructive">{errors.password.message}</p>}
            </div>

            <Button type="submit" size="lg" className="group w-full" disabled={login.isPending}>
              {login.isPending ? "Verificando acesso…" : "Entrar no painel"}
              {!login.isPending && <ArrowRight className="h-[1.125rem] w-[1.125rem] transition-transform group-hover:translate-x-1" />}
            </Button>
          </form>

          <p className="mt-8 flex items-start gap-2.5 border-t pt-6 text-sm leading-relaxed text-muted-foreground">
            <ShieldCheck className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
            Este painel está disponível exclusivamente em admin.bindnet.local.com.
          </p>
        </div>
      </section>
    </main>
  );
}
