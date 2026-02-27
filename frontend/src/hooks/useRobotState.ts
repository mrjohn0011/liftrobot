import { useQuery } from "@tanstack/react-query";
import { robotApi } from "../api/robot";

export function useRobotState() {
  return useQuery({
    queryKey: ["robotState"],
    queryFn: robotApi.state,
    enabled: false,
    retry: false,
  });
}
