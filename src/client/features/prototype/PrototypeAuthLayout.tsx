import type { ReactNode } from "react";
import { Link } from "react-router";
import { usePrototypeArt } from "./use-prototype-art";

export function PrototypeAuthLayout({ children }: { children: ReactNode }) {
  usePrototypeArt();
  return (
    <main className="prototype-auth" id="main">
      <header className="topnav"><Link className="logo" to="/"><canvas data-art="bird" />Little Bird</Link><div className="spacer" /><span className="sm mute">City Gate · Secure checkpoint</span></header>
      <canvas data-world="map" aria-hidden="true" />
      <div className="prototype-auth-shade" /><div className="scanlines" />
      <div className="prototype-auth-content"><aside><div className="panel-ornate"><canvas data-person="ben" data-scale="7" /></div><p className="xs gold">Officer Ben Carter</p><h2 className="d d-md">Identity checkpoint</h2><p>Your password is verified by FG01. Role and session state come only from the server.</p></aside>{children}</div>
    </main>
  );
}
