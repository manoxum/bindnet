import { cn } from "@/lib/utils";

interface SetupStepperProps {
  steps: string[];
  currentStep: number;
}

export function SetupStepper({ steps, currentStep }: SetupStepperProps) {
  return (
    <ol className="flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-sm">
      {steps.map((label, index) => (
        <li key={label} className="flex items-center gap-2">
          <span
            className={cn(
              "flex h-6 w-6 items-center justify-center rounded-full border text-xs font-medium",
              index === currentStep && "border-primary bg-primary text-primary-foreground",
              index < currentStep && "border-primary/50 bg-primary/10 text-primary",
              index > currentStep && "border-muted-foreground/30 text-muted-foreground",
            )}
          >
            {index + 1}
          </span>
          <span className={cn(index === currentStep ? "font-medium" : "hidden text-muted-foreground sm:inline")}>{label}</span>
          {index < steps.length - 1 && <span className="hidden h-px w-3 min-[360px]:block sm:mx-1 sm:w-6 bg-border" />}
        </li>
      ))}
    </ol>
  );
}
