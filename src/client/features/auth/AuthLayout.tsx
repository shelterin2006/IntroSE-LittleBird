import type { ReactNode } from "react";
import { Link } from "react-router";
import { CharacterPortrait, MapBackdrop, PixelIcon } from "../world/art/PixelCanvas";

export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <main className="auth-shell" id="main">
      <header className="topnav">
        <Link className="logo" to="/">
          <PixelIcon name="bird" aria-hidden="true" />
          Little Bird
        </Link>
        <div className="spacer" />
        <span className="sm mute">City Gate · Secure checkpoint</span>
      </header>
      <MapBackdrop mapId="night-city" mode="map" aria-hidden="true" />
      <div className="auth-shade" />
      <div className="scanlines" />
      <div className="auth-content">
        <aside>
          <div className="panel-ornate">
            <CharacterPortrait who="ben" scale={7} aria-hidden="true" />
          </div>
          <p className="xs gold">Officer Ben Carter</p>
          <h2 className="d d-md">Identity checkpoint</h2>
          <p>Your password is verified by FG01. Role and session state come only from the server.</p>
        </aside>
        {children}
      </div>
    </main>
  );
}
