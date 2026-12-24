program main
  character(len=64) :: name
  read (*, *) name
  print "(a)", "hello " // trim(name)
end program main
