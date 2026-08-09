/**
 * Landing — desktop/tablet. Solo CTA para stores.
 */

export function LandingPage() {
  return (
    <div className="hidden md:flex min-h-screen bg-bg-base items-center justify-center p-8">
      <div className="max-w-lg text-center">
        <h1 className="font-display text-5xl text-text-primary mb-4">
          Social <span className="text-primary italic">Citas</span>
        </h1>
        <p className="text-text-secondary text-lg mb-8">
          La app de citas que NO discrimina.
          <br />
          Mainstream, lifestyle, LGBTQ+ y más — en UNA sola app.
        </p>

        <div className="bg-bg-surface border border-bg-divider rounded-xl p-6 mb-6 shadow-lg">
          <h2 className="text-text-primary font-semibold mb-4">
            Descarga la App
          </h2>
          <div className="flex gap-4 justify-center flex-wrap">
            <button className="bg-white text-black px-6 py-3 rounded-md font-medium flex items-center gap-2">
              <svg className="w-6 h-6" viewBox="0 0 24 24" fill="currentColor">
                <path d="M17.05 20.28c-.98.95-2.05.8-3.08.35-1.09-.46-2.09-.48-3.24 0-1.44.62-2.2.44-3.06-.35C2.79 15.25 3.51 7.59 9.05 7.31c1.35.07 2.29.74 3.08.8 1.18-.24 2.31-.93 3.57-.84 1.51.12 2.65.72 3.4 1.8-3.12 1.87-2.38 5.98.48 7.13-.57 1.5-1.31 2.99-2.54 4.09l.01-.01zM12.03 7.25c-.15-2.23 1.66-4.07 3.74-4.25.29 2.58-2.34 4.5-3.74 4.25z" />
              </svg>
              App Store
            </button>
            <button className="bg-white text-black px-6 py-3 rounded-md font-medium flex items-center gap-2">
              <svg className="w-6 h-6" viewBox="0 0 24 24" fill="currentColor">
                <path d="M3.609 1.814L13.792 12 3.61 22.186a.996.996 0 01-.61-.92V2.734a1 1 0 01.609-.92zm10.89 10.893l2.302 2.302-10.937 6.333 8.635-8.635zm3.199-3.198l2.807 1.626a1 1 0 010 1.73l-2.808 1.626L15.206 12l2.492-2.491zM5.864 2.658L16.8 8.99l-2.302 2.302-8.634-8.634z" />
              </svg>
              Google Play
            </button>
          </div>
        </div>

        <p className="text-text-muted text-sm">versión móvil disponible</p>
      </div>
    </div>
  );
}
