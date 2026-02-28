import { useQuery } from "@tanstack/react-query";
import { robotApi } from "../api/robot";

export function useRegistry() {
  return useQuery({
    queryKey: ["registry"],
    queryFn: robotApi.registry,
    refetchInterval: 2000,
    retry: false,
  });
}
