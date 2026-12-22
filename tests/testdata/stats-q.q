/ Regenerates stats-q.txt, q's results for the libs/stats.goal statistics verbs.
/ Run from this directory: q stats-q.q -q
/ Each line: n, x (n values), y (n values), then
/ avg x, var x, svar x, dev x, sdev x, x cov y, x scov y, x cor y.
/ Some rows contain nulls (0n), which q ignores (pairwise for cov/scov/cor).
\P 0
system "S 20261214";
mk:{[i]
  n:2+rand 60; m:(rand 2)*10 xexp rand 4.0; s:10 xexp -1+rand 3.0;
  a:m+s*(n?1.0)-0.5; b:((-1+rand 3.0)*a)+s*(n?1.0)-0.5;
  if[i<40; a[(rand 3)?n]:0n; b[(rand 3)?n]:0n];
  " " sv {$[null x;"0n";string x]} each (`float$n),a,b,(avg a;var a;svar a;dev a;sdev a;a cov b;a scov b;a cor b)}
(hsym `$"stats-q.txt") 0: mk each til 200;
exit 0
