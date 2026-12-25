use strict; use DynaLoader;
my $lib = DynaLoader::dl_load_file($ARGV[0], 0) or die DynaLoader::dl_error();
my $run = DynaLoader::dl_find_symbol($lib, "cherri_run") or die "no symbol";
DynaLoader::dl_install_xsub("main::run", $run); run();
