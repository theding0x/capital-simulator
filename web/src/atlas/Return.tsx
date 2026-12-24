/** Vol. III ends where the reader began: the way back from the revenues to the rings. */
export function ReturnToSurface({ onReturn }: { onReturn: () => void }) {
  return (
    <section className="gr-card sf-back">
      <div className="strat-eyebrow">Vol III &middot; Ch. 1 &mdash; the return to the surface</div>
      <h3 className="strat-h">Back to the capitals of the beginning</h3>
      <p className="strat-gloss">
        The forms of capital in this volume{" "}
        <em>
          &ldquo;approach step by step the form which they assume on the surface of society, in the
          action of different capitals upon one another, in competition, and in the ordinary
          consciousness of the agents of production themselves&rdquo;
        </em>{" "}
        (Ch. 1). The rings on the surface are the same as before. They can now be read with what has
        been found below: how much surplus-value each capital produces, how much it receives, and
        how that divides into profit of enterprise, interest and rent.
      </p>
      <button type="button" className="sf-return" onClick={onReturn}>
        <span aria-hidden="true">&uarr;</span> Return to the surface
      </button>
    </section>
  );
}
