# Regenerates the R reference values used by rng/core_test.go.
# They must come from R for x86-64: R's normals differ in the last bit on
# arm64, which fuses a*b+c into FMA. From this directory, on any machine:
#   docker run --rm --platform linux/amd64 -v "$PWD":/w -w /w \
#     rocker/r-ver:4.6.2 Rscript gen.R
stopifnot(RNGkind()[1:2] == c("Mersenne-Twister", "Inversion"))
h <- function(x) sprintf("%a", x)
for (s in c(1234L, 1L, 42L, -7L, 0L, 2147483647L)) {
  set.seed(s); writeLines(as.character(.Random.seed[-1]), sprintf("state_%d.txt", s))
  set.seed(s); writeLines(h(runif(2000)), sprintf("runif_%d.txt", s))
  set.seed(s); writeLines(h(rnorm(2000)), sprintf("rnorm_%d.txt", s))
}
set.seed(99)
p <- c(runif(5000), 10^-runif(5000, 0, 300), 1 - 10^-runif(2000, 0, 15),
       0.075, 0.925, 0.5, 1e-320, 4.9e-324, exp(-25), 1 - exp(-25))
writeLines(paste(h(p), h(qnorm(p))), "qnorm.txt")
set.seed(1234)
writeLines(h(c(rnorm(10, 3, 0.1), rnorm(10, mean = 1:10, sd = c(0.5, 2)), rnorm(3, 5, 0), rnorm(2))), "rnorm_meansd.txt")
set.seed(1234)
writeLines(h(c(runif(10, 3, 7.5), runif(10, min = -(1:5), max = c(2, 2.5)), runif(3, 2, 2), runif(2))), "runif_minmax.txt")
