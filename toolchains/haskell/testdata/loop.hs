main :: IO ()
main = loop 0
  where
    loop :: Int -> IO ()
    loop n = if n < 0 then pure () else loop ((n + 1) `mod` 1000)
