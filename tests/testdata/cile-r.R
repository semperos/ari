# Regenerates cile-r.txt, R's default quantile (type 7), for stats.cile.
# Run from this directory: Rscript cile-r.R   (written with R 4.6.2)
# Each line: n, p, x (n values), quantile(x, p, type = 7).
set.seed(3)
rows <- replicate(300, {
  n <- sample(1:40, 1); x <- round(rnorm(n) * 10^runif(1, -2, 6), 6); p <- runif(1)
  paste(sprintf("%.17g", c(n, p, x, quantile(x, p, names = FALSE, type = 7))), collapse = " ")
})
writeLines(rows, "cile-r.txt")
