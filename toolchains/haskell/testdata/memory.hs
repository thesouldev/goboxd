main :: IO ()
main = do
  let numbers = [1 ..] :: [Integer]
  print (sum (takeWhile (< 10 ^ 12) numbers))
  print (length numbers)
