program main
  integer, pointer, volatile :: block(:)
  do
    allocate (block(262144))
    block = 1
  end do
end program main
