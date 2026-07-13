import "reflect-metadata";
import { VELAFETCH_EVENT, VELAFETCH_METHOD } from "@velafetch/shared-common";

export const handle = (route: string) => {
  return (target: any, propertyName: string): void => {
    Reflect.defineMetadata(VELAFETCH_METHOD, "handle", target, propertyName);
    Reflect.defineMetadata(VELAFETCH_EVENT, route, target, propertyName);
  };
};
