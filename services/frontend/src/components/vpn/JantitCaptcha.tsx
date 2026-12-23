import { useEffect, useRef, useState } from "react";
import { Button } from "@/components/ui/button";

type CaptchaApi = {
  render: (element: HTMLElement, options: Record<string, unknown>) => string;
  execute: (id: string) => void;
  remove: (id: string) => void;
};
type CaptchaWindow = Window & { hcaptcha?: CaptchaApi; bindnetJantitCaptchaReady?: () => void };
let loading: Promise<CaptchaApi> | undefined;

function loadCaptcha(): Promise<CaptchaApi> {
  const existing = (window as CaptchaWindow).hcaptcha;
  if (existing) return Promise.resolve(existing);
  if (loading) return loading;
  loading = new Promise<CaptchaApi>((resolve, reject) => {
    const script = document.createElement("script");
    script.src = "https://js.hcaptcha.com/1/api.js?render=explicit&onload=bindnetJantitCaptchaReady";
    script.async = true;
    const timer = window.setTimeout(() => { script.remove(); reject(new Error("O CAPTCHA demorou a carregar.")); }, 15_000);
    (window as CaptchaWindow).bindnetJantitCaptchaReady = () => {
      window.clearTimeout(timer);
      const api = (window as CaptchaWindow).hcaptcha;
      if (api) resolve(api); else reject(new Error("O CAPTCHA não ficou disponível."));
    };
    script.onerror = () => { script.remove(); window.clearTimeout(timer); reject(new Error("Não foi possível carregar o CAPTCHA.")); };
    document.head.appendChild(script);
  }).catch((error) => { loading = undefined; throw error; });
  return loading;
}

export function JantitCaptcha({ siteKey, onToken }: { siteKey: string; onToken: (token: string) => void }) {
  const element = useRef<HTMLDivElement>(null);
  const tokenHandler = useRef(onToken);
  tokenHandler.current = onToken;
  const [message, setMessage] = useState("A tentar a validação automática do hCaptcha…");
  const [retry, setRetry] = useState(0);
  useEffect(() => {
    let cancelled = false;
    let widget: string | undefined;
    let api: CaptchaApi | undefined;
    loadCaptcha().then((loaded) => {
      if (cancelled || !element.current) return;
      api = loaded;
      widget = api.render(element.current, {
        sitekey: siteKey,
        size: "invisible",
        callback: (token: string) => { if (!cancelled) tokenHandler.current(token); },
        "open-callback": () => { if (!cancelled) setMessage("Resolva o desafio apresentado pelo hCaptcha para continuar."); },
        "error-callback": () => { if (!cancelled) setMessage("O CAPTCHA não pôde validar este domínio. Tente novamente ou conclua no site oficial abaixo."); },
        "expired-callback": () => { if (!cancelled) setMessage("O CAPTCHA expirou. Tente novamente."); },
        "close-callback": () => { if (!cancelled) setMessage("Desafio fechado. Pode tentar novamente ou concluir no site oficial."); },
      });
      api.execute(widget);
    }).catch((error: Error) => { if (!cancelled) setMessage(error.message); });
    return () => { cancelled = true; if (widget !== undefined) api?.remove(widget); };
  }, [siteKey, retry]);
  return (
    <div className="space-y-2">
      <div ref={element} />
      <p role="status" className="text-sm text-muted-foreground">{message}</p>
      <Button type="button" variant="outline" onClick={() => setRetry((value) => value + 1)}>Resolver CAPTCHA</Button>
      <p className="text-xs text-muted-foreground">
        Protegido por hCaptcha: <a className="underline" href="https://www.hcaptcha.com/privacy" target="_blank" rel="noreferrer">privacidade</a>
        {" e "}<a className="underline" href="https://www.hcaptcha.com/terms" target="_blank" rel="noreferrer">termos</a>.
      </p>
    </div>
  );
}
