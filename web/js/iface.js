// Which way traffic flows on an interface and what to call it. On the WAN
// rx is the download; on a bridge, its ports and an access point the router
// transmits what the clients download.
export function flow(iface) {
  return iface && iface.lan ? { down: "tx", up: "rx" } : { down: "rx", up: "tx" };
}

export const downBps = (iface) => iface[`${flow(iface).down}_bps`];
export const upBps = (iface) => iface[`${flow(iface).up}_bps`];

// The rx and tx buckets of one interface as download and upload.
export function directed(iface, data) {
  const f = flow(iface);
  return { down: (data && data[f.down]) || [], up: (data && data[f.up]) || [] };
}

export const isRadio = (iface) => iface.type === "wifi" || iface.type === "wlan" || Boolean(iface.band);

export const ifaceLabel = (iface) => (iface.band ? `Wi-Fi ${iface.band}` : iface.name);

export const clientsText = (iface) => `${iface.clients || 0} client${iface.clients === 1 ? "" : "s"}`;
